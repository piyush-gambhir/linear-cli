package cmd

import (
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/piyush-gambhir/linear-cli/cli-go/internal/config"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/report"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/version"
)

// reportRepo receives bug reports.
const reportRepo = "piyush-gambhir/linear-cli"

// recentFailure is how old the last failure may be and still be attached by default.
const recentFailure = 15 * time.Minute

func reportConfig() report.Config {
	return report.Config{
		App:          "linear",
		Repo:         reportRepo,
		Dir:          config.ConfigDir(),
		Version:      version.Version,
		Commit:       version.Commit,
		Auth:         reportAuthType(),
		AllowedHosts: []string{"api.linear.app", "linear.app", "uploads.linear.app", "github.com"},
	}
}

func reportAuthType() string {
	switch {
	case os.Getenv("LINEAR_API_KEY") != "":
		return "api_key"
	case os.Getenv("LINEAR_ACCESS_TOKEN") != "":
		return "oauth2"
	case cfg != nil:
		if p, ok := cfg.Profiles[cfg.CurrentProfile]; ok {
			return p.EffectiveAuthType()
		}
	}
	return ""
}

func newReportBugCmd() *cobra.Command {
	var title, desc string
	var noLast, last, dryRun bool
	c := &cobra.Command{
		Use:     "report-bug",
		Aliases: []string{"bug", "report"},
		Short:   "Report a bug in this CLI to its maintainers (scrubbed GitHub issue)",
		Long: `Report a bug in this CLI as a GitHub issue on ` + reportRepo + `.

Use it when the CLI itself misbehaves: a crash, wrong or missing output, a
confusing error, a flag that does not work, or a missing feature you needed.
Not for login problems, typos, permission errors or Linear outages.

The last failed linear command (if it failed in the last 15 minutes) is
attached automatically. Everything is scrubbed before it leaves your machine:
the command keeps only its words and flag names, and tokens, emails, URLs,
hosts, IPs, ids, issue keys and quoted text are removed from the error and from
your title and description, as are the values you typed if the server echoes
them back. The report includes the CLI version, OS and auth method, never your
workspace or account.

Reports are public. To turn reporting off, set NO_BUG_REPORTS=1 (every CLI by
this author) or LINEAR_NO_BUG_REPORTS=1 (this one): nothing is recorded and
report-bug refuses to file.

Filed with the GitHub CLI (gh) when it is installed and signed in; an open
report with the same title gets a comment instead of a duplicate. Without gh,
a prefilled link to open the issue is printed. At most 5 reports a day.`,
		Example: `  linear report-bug -t "issue create ignores --milestone" -d "Created an issue with --milestone M1; it had no milestone"
  linear report-bug -t "crash on issue list --filter" --dry-run`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			rc := reportConfig()
			r := report.Report{Title: title, Description: desc}
			if !noLast {
				f, err := report.LastFailure(rc)
				switch {
				case err == nil && (last || failedRecently(f.At)):
					r.Failure = f
				case last:
					return err
				}
			}
			if dryRun {
				t, body := report.Preview(rc, r)
				if machineOutput() {
					return render(map[string]any{"title": t, "body": body, "repo": rc.Repo}, nil)
				}
				fmt.Printf("Title: %s\n\n%s", t, body)
				return nil
			}
			res, err := report.Submit(rc, r)
			if err != nil {
				return err
			}
			switch res.Action {
			case "created":
				info("Filed %s", res.URL)
			case "commented":
				info("An open report has the same title; added this occurrence to %s", res.URL)
			default:
				info("GitHub CLI (gh) is not available or not signed in. Open this link to file the report:")
			}
			if machineOutput() {
				return render(res, nil)
			}
			fmt.Println(res.URL)
			return nil
		},
	}
	c.Flags().StringVarP(&title, "title", "t", "", "One line: what broke (required)")
	c.Flags().StringVarP(&desc, "description", "d", "", "What you ran, what you expected, what happened instead")
	c.Flags().BoolVar(&last, "last", false, "Attach the last failed command even if it is older than 15 minutes")
	c.Flags().BoolVar(&noLast, "no-last", false, "Do not attach the last failed command")
	c.Flags().BoolVar(&dryRun, "dry-run", false, "Show the report without filing it")
	c.MarkFlagsMutuallyExclusive("last", "no-last")
	return noClient(c)
}

func failedRecently(at string) bool {
	t, err := time.Parse(time.RFC3339, at)
	return err == nil && time.Since(t) < recentFailure
}

// maskedCommandLine renders args with every value replaced, for bug reports,
// and returns the values so they can be removed from the error text too.
func maskedCommandLine(args []string) (string, []string) {
	cur := rootCmd
	isCommand := func(word string, _ int) bool {
		for _, c := range cur.Commands() {
			if c.Name() == word || slices.Contains(c.Aliases, word) {
				cur = c
				return true
			}
		}
		return false
	}
	takesValue := func(name string) bool {
		for c := cur; c != nil; c = c.Parent() {
			for _, fs := range []*pflag.FlagSet{c.Flags(), c.PersistentFlags()} {
				var f *pflag.Flag
				if len(name) == 1 {
					f = fs.ShorthandLookup(name)
				} else {
					f = fs.Lookup(name)
				}
				if f != nil {
					return f.NoOptDefVal == ""
				}
			}
		}
		return false
	}
	return report.MaskArgsValues("linear", args, isCommand, takesValue)
}

// recordFailure keeps a scrubbed copy of a failed command for report-bug.
func recordFailure(args []string, err error) {
	if len(args) > 0 && (args[0] == "report-bug" || args[0] == "bug" || args[0] == "report") {
		return
	}
	rc := reportConfig()
	masked, values := maskedCommandLine(args)
	rc.Values = values
	report.RecordFailure(rc, masked, err)
}
