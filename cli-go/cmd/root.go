package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/piyush-gambhir/linear-cli/cli-go/internal/auth"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/client"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/config"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/output"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/report"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/update"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/version"
)

const repoSlug = "piyush-gambhir/linear-cli"

const groupDispatcherKey = "linear.groupDispatcher"

var (
	outputFormat string
	profileFlag  string
	apiKeyFlag   string
	teamFlag     string
	noColorFlag  bool
	verboseFlag  bool
	readOnlyFlag bool
	noInputFlag  bool
	quietFlag    bool

	cfg               *config.Config
	activeProfileName string
	activeProfile     config.Profile
	lc                *client.Client
	outFormat         output.Format

	OutputFormat string

	updateResult     chan string
	updateChecker    *update.Checker
	updateNoticeWait = updateNoticeGrace
)

const updateNoticeGrace = time.Second

var rootCmd = &cobra.Command{
	Use:   "linear",
	Short: "Linear CLI: manage Linear issues, projects and cycles from the command line",
	Long: `A command-line interface for Linear (linear.app) over its GraphQL API.

Manage issues, comments, attachments, relations, projects, milestones, cycles,
teams, labels, documents, initiatives, views, notifications and webhooks from
the terminal. Designed for both humans and coding agents.

Quick start:
  linear auth login                    # log in with your browser (OAuth) or an API key
  linear issue mine                    # your open issues
  linear issue create -t "Fix login" --team ENG
  linear issue start                   # start the issue named in your git branch
  linear issue get ENG-123 -o json

Every list/get command supports -o json and -o yaml for machine-readable output.
Raw GraphQL: linear api 'query { viewer { id name } }'

Full command reference (for agents/LLMs): https://github.com/piyush-gambhir/linear-cli/blob/main/docs/llms.txt
Claude Code skill: https://github.com/piyush-gambhir/linear-cli/blob/main/linear/SKILL.md`,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if v, ok := os.LookupEnv("LINEAR_NO_INPUT"); ok && truthy(v) {
			noInputFlag = true
		}
		if !cmd.Flags().Changed("quiet") {
			if v, ok := os.LookupEnv("LINEAR_QUIET"); ok && truthy(v) {
				quietFlag = true
			}
		}

		updateResult = nil
		if updateNotifierEnabled(cmd) {
			startBackgroundUpdateCheck()
		}

		var err error
		outFormat, err = output.ParseFormat(outputFormat)
		if err != nil {
			return err
		}
		OutputFormat = outputFormat

		if isClientlessCommand(cmd) {
			return nil
		}
		if err := loadConfigOnly(); err != nil {
			return err
		}
		if outputFormat == "" && cfg.Defaults.Output != "" {
			outFormat, _ = output.ParseFormat(cfg.Defaults.Output)
			OutputFormat = cfg.Defaults.Output
		}
		if cmd.Annotations["no-client"] == "true" || cmd.Annotations[groupDispatcherKey] == "true" || !cmd.Runnable() {
			return nil
		}

		profile, err := resolveProfile(cmd)
		if err != nil {
			return err
		}
		if err := checkReadOnly(cmd, profile); err != nil {
			return err
		}
		return connect(cmd.Context(), profile, activeProfileName)
	},
	PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
		if updateResult == nil {
			return nil
		}
		var latest string
		select {
		case latest = <-updateResult:
		default:
			select {
			case latest = <-updateResult:
			case <-time.After(updateNoticeWait):
				return nil
			}
		}
		printUpdateNotice(cmd.ErrOrStderr(), updateChecker, latest)
		return nil
	},
}

// connect builds the API client for profile. Tokens renewed during the run are
// written back to the stored profile under the config lock, unless they came
// from the environment.
func connect(ctx context.Context, profile config.Profile, name string) error {
	if !profile.HasCredentials() {
		return fmt.Errorf("not logged in to Linear. Run 'linear auth login', or set LINEAR_API_KEY (create a key at %s)", auth.APIKeySettings)
	}
	var locker auth.ProfileLocker
	if _, stored := cfg.Profiles[name]; stored && os.Getenv("LINEAR_ACCESS_TOKEN") == "" {
		locker = func(fn func(p *config.Profile) error) error { return config.UpdateProfile(name, fn) }
	}
	authr, err := auth.New(profile, locker)
	if err != nil {
		return err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	activeProfile = profile
	lc = client.New(authr, profile.EffectiveAPIURL(), verboseFlag).WithContext(ctx)
	return nil
}

func loadConfigOnly() error {
	var err error
	cfg, err = config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}
	return nil
}

func profileNameFromFlags() string {
	if profileFlag != "" {
		return profileFlag
	}
	return os.Getenv("LINEAR_PROFILE")
}

func resolveProfile(cmd *cobra.Command) (config.Profile, error) {
	flags := config.FlagValues{
		APIKey:    apiKeyFlag,
		Team:      teamFlag,
		APIKeySet: cmd.Flags().Changed("api-key"),
		TeamSet:   cmd.Flags().Changed("team"),
	}
	eff := profileNameFromFlags()
	activeProfileName = eff
	if activeProfileName == "" {
		activeProfileName = cfg.CurrentProfile
	}
	profile, err := config.ResolveAuth(flags, os.LookupEnv, cfg, eff)
	if err != nil {
		return config.Profile{}, fmt.Errorf("resolving credentials: %w", err)
	}
	return profile, nil
}

func checkReadOnly(cmd *cobra.Command, profile config.Profile) error {
	effective := profile.ReadOnly || readOnlyFlag
	if !effective || cmd.Annotations == nil {
		return nil
	}
	if cmd.Annotations["mutates"] == "true" {
		return fmt.Errorf("command '%s' is blocked in read-only mode; remove read_only from the profile or unset LINEAR_READ_ONLY / --read-only to permit writes", cmd.CommandPath())
	}
	if cmd.Annotations["writes-local"] == "true" {
		return fmt.Errorf("command '%s' writes local files and is blocked in read-only mode", cmd.CommandPath())
	}
	return nil
}

func readOnlyActive() bool { return readOnlyFlag || activeProfile.ReadOnly }

func isClientlessCommand(cmd *cobra.Command) bool {
	top := cmd
	for top.HasParent() && top.Parent().HasParent() {
		top = top.Parent()
	}
	switch name := top.Name(); name {
	case "update", "version", "completion", "help", "commands":
		return true
	default:
		return strings.HasPrefix(name, "__complete")
	}
}

func updateNotifierEnabled(cmd *cobra.Command) bool {
	if isClientlessCommand(cmd) {
		return false
	}
	return !quietFlag &&
		!update.NotifierDisabledByEnv("LINEAR", os.Getenv) &&
		update.IsRelease(version.Version) &&
		stderrIsTerminal()
}

func startBackgroundUpdateCheck() {
	ch := make(chan string, 1)
	checker := newUpdateChecker(3 * time.Second)
	updateResult, updateChecker = ch, checker
	if latest, ok := checker.Cached(); ok {
		ch <- latest
		return
	}
	if err := checker.RecordAttempt(); err != nil {
		updateResult = nil
		return
	}
	go func() {
		latest, _ := checker.Latest(context.Background(), false)
		ch <- latest
	}()
}

func truthy(v string) bool {
	v = strings.TrimSpace(v)
	return strings.EqualFold(v, "true") || v == "1" || strings.EqualFold(v, "yes")
}

func RootCmd() *cobra.Command { return rootCmd }

func Execute() {
	if runtime.GOOS == "windows" {
		if exe, err := executablePath(); err == nil {
			update.RemoveStaleOld(exe)
		}
	}
	defer func() {
		if r := recover(); r != nil {
			err := fmt.Errorf("panic: %v\n%s", r, debug.Stack())
			recordFailure(os.Args[1:], err)
			fmt.Fprintf(os.Stderr, "linear crashed: %v\n", r)
			if off, _ := report.Disabled("linear"); !off {
				fmt.Fprintf(os.Stderr, "This is a bug. Report it (details are scrubbed first):\n  linear report-bug -t \"crash: <what you ran>\"\n")
			}
			os.Exit(2)
		}
	}()
	if err := rootCmd.Execute(); err != nil {
		recordFailure(os.Args[1:], err)
		statusCode := 0
		if apiErr, ok := errors.AsType[*client.APIError](err); ok {
			statusCode = apiErr.StatusCode
		}
		output.WriteError(os.Stderr, ErrorFormat(os.Args[1:]), err, statusCode)
		os.Exit(1)
	}
}

func ErrorFormat(args []string) output.Format {
	name := OutputFormat
	if name == "" {
		name = outputFlagFromArgs(args)
	}
	format, err := output.ParseFormat(name)
	if err != nil {
		return output.FormatTable
	}
	return format
}

func outputFlagFromArgs(args []string) string {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			return ""
		case a == "-o" || a == "--output":
			if i+1 < len(args) {
				return args[i+1]
			}
		case strings.HasPrefix(a, "--output="):
			return strings.TrimPrefix(a, "--output=")
		case strings.HasPrefix(a, "-o") && len(a) > 2 && !strings.HasPrefix(a, "--"):
			return strings.TrimPrefix(a[2:], "=")
		}
	}
	return ""
}

func init() {
	pf := rootCmd.PersistentFlags()
	pf.StringVarP(&outputFormat, "output", "o", "", "Output format: table, json, yaml")
	pf.StringVar(&profileFlag, "profile", "", "Profile (workspace login) to use; env LINEAR_PROFILE")
	pf.StringVar(&apiKeyFlag, "api-key", "", "Linear API key override (prefer the LINEAR_API_KEY env var)")
	pf.StringVar(&teamFlag, "team", "", "Default team key, name or id for commands that need one; env LINEAR_TEAM")
	pf.BoolVar(&noColorFlag, "no-color", false, "Disable color output")
	pf.BoolVarP(&verboseFlag, "verbose", "v", false, "Log HTTP requests and rate-limit headers to stderr")
	pf.BoolVar(&readOnlyFlag, "read-only", false, "Block write operations (safety mode for agents); env LINEAR_READ_ONLY")
	pf.BoolVar(&noInputFlag, "no-input", false, "Disable all interactive prompts (for CI/agents); env LINEAR_NO_INPUT")
	pf.BoolVarP(&quietFlag, "quiet", "q", false, "Suppress informational output on stderr")

	rootCmd.AddCommand(
		newReportBugCmd(),
		newCommandsCmd(),
		newVersionCmd(),
		newUpdateCmd(),
		newAuthCmd(),
		newConfigCmd(),
		newWhoamiCmd(),
		newStatusCmd(),
		newOrgCmd(),
		newIssueCmd(),
		newCommentCmd(),
		newTeamCmd(),
		newUserCmd(),
		newStateCmd(),
		newLabelCmd(),
		newCycleCmd(),
		newProjectCmd(),
		newMilestoneCmd(),
		newProjectUpdateCmd(),
		newDocumentCmd(),
		newInitiativeCmd(),
		newViewCmd(),
		newNotificationCmd(),
		newWebhookCmd(),
		newAPICmd(),
	)

	enforceGroupNoArgs(rootCmd)
}

func enforceGroupNoArgs(c *cobra.Command) {
	if c.HasSubCommands() && c.Run == nil && c.RunE == nil {
		if c.Annotations == nil {
			c.Annotations = map[string]string{}
		}
		c.Annotations[groupDispatcherKey] = "true"
		c.RunE = func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return fmt.Errorf("unknown command %q for %q\nRun '%s --help' for available commands", args[0], cmd.CommandPath(), cmd.CommandPath())
			}
			return cmd.Help()
		}
	}
	for _, sub := range c.Commands() {
		enforceGroupNoArgs(sub)
	}
}
