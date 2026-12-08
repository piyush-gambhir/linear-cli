package cmd

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/piyush-gambhir/linear-cli/cli-go/internal/client"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/config"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/output"
)

type statusReport struct {
	OK        bool                 `json:"ok"`
	Endpoint  string               `json:"endpoint"`
	Auth      string               `json:"auth"`
	User      *client.User         `json:"user"`
	Workspace *client.Organization `json:"workspace"`
	RateLimit *client.RateLimit    `json:"rate_limit,omitempty"`
	LatencyMS int64                `json:"latency_ms"`
}

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Check connectivity, the login, and API rate-limit headroom",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			start := time.Now()
			me, err := lc.Viewer()
			if err != nil {
				return err
			}
			latency := time.Since(start)
			org, err := lc.Organization()
			if err != nil {
				return err
			}
			rl, _ := lc.RateLimit()
			rep := statusReport{OK: true, Endpoint: lc.Endpoint(), Auth: lc.AuthDescription(), User: me, Workspace: org, RateLimit: rl, LatencyMS: latency.Milliseconds()}
			if machineOutput() {
				return render(rep, nil)
			}
			w := os.Stdout
			kv(w, "Endpoint", rep.Endpoint)
			kv(w, "Latency", fmt.Sprintf("%dms", rep.LatencyMS))
			kv(w, "Workspace", fmt.Sprintf("%s (%s), %d users", org.Name, org.URLKey, int(org.UserCount)))
			kv(w, "User", fmt.Sprintf("%s <%s>", me.DisplayName, me.Email))
			kv(w, "Auth", rep.Auth)
			if rl != nil {
				for _, l := range rl.Limits {
					reset := time.UnixMilli(int64(l.Reset)).Local().Format("15:04:05")
					kv(w, "Limit", fmt.Sprintf("%s: %s of %s left (resets %s)", l.Type, strconv.FormatFloat(l.RemainingAmount, 'f', 0, 64), strconv.FormatFloat(l.AllowedAmount, 'f', 0, 64), reset))
				}
			}
			return nil
		},
	}
}

func newOrgCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "org",
		Aliases: []string{"workspace"},
		Short:   "Show the workspace (organization)",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			org, err := lc.Organization()
			if err != nil {
				return err
			}
			return render(org, &output.TableDef{
				Headers: []string{"ID", "NAME", "URL KEY", "USERS", "CREATED"},
				RowFunc: func(item any) []string {
					o := item.(*client.Organization)
					return []string{o.ID, o.Name, o.URLKey, fmt.Sprint(int(o.UserCount)), shortDate(o.CreatedAt)}
				},
			})
		},
	}
}

var configKeys = map[string]string{
	"team":      "default team key for commands that need one",
	"read_only": "true blocks every write command for this profile",
	"output":    "default output format for every profile: table, json or yaml",
}

func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Show or change settings of the current profile",
		Long: `Show or change settings. Keys:
  team       default team key for commands that need one (per profile)
  read_only  true blocks every write command (per profile; agent safety)
  output     default output format: table, json or yaml (all profiles)

Examples:
  linear config set team ENG
  linear config set read_only true
  linear config get team
  linear config list
  linear config path`,
	}
	cmd.AddCommand(noClient(&cobra.Command{
		Use:   "list",
		Short: "Show the settings of the current profile",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := currentProfileName()
			p := cfg.Profiles[name]
			vals := map[string]string{"profile": name, "team": p.Team, "read_only": fmt.Sprint(p.ReadOnly), "output": cfg.Defaults.Output}
			if machineOutput() {
				return render(vals, nil)
			}
			keys := make([]string, 0, len(vals))
			for k := range vals {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				fmt.Printf("%-10s %s\n", k, dash(vals[k]))
			}
			return nil
		},
	}))
	cmd.AddCommand(noClient(&cobra.Command{
		Use:   "get <key>",
		Short: "Print one setting",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p := cfg.Profiles[currentProfileName()]
			switch args[0] {
			case "team":
				fmt.Println(p.Team)
			case "read_only":
				fmt.Println(p.ReadOnly)
			case "output":
				fmt.Println(cfg.Defaults.Output)
			default:
				return unknownKey(args[0])
			}
			return nil
		},
	}))
	set := noClient(&cobra.Command{
		Use:   "set <key> <value>",
		Short: "Change a setting (use \"\" to clear)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key, val := args[0], strings.TrimSpace(args[1])
			name := currentProfileName()
			return config.Update(func(c *config.Config) error {
				if key == "output" {
					if val != "" {
						if _, err := output.ParseFormat(val); err != nil {
							return err
						}
					}
					c.Defaults.Output = val
					return nil
				}
				p, ok := c.Profiles[name]
				if !ok {
					return fmt.Errorf("no saved profile to change; run 'linear auth login' first")
				}
				switch key {
				case "team":
					p.Team = strings.ToUpper(val)
				case "read_only":
					b, err := strconv.ParseBool(val)
					if err != nil && val != "" {
						return fmt.Errorf("read_only must be true or false")
					}
					p.ReadOnly = b
				default:
					return unknownKey(key)
				}
				c.Profiles[name] = p
				info("Set %s=%s for profile %q", key, val, name)
				return printResult("set", map[string]any{"key": key, "value": val, "profile": name})
			})
		},
	})
	set.Annotations["writes-local"] = "true"
	cmd.AddCommand(set)
	cmd.AddCommand(noClient(&cobra.Command{
		Use:   "path",
		Short: "Print the config file path",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println(config.ConfigPath())
			return nil
		},
	}))
	return cmd
}

func currentProfileName() string {
	if n := profileNameFromFlags(); n != "" {
		return n
	}
	return cfg.CurrentProfile
}

func unknownKey(k string) error {
	keys := make([]string, 0, len(configKeys))
	for key := range configKeys {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return fmt.Errorf("unknown key %q (use %s)", k, strings.Join(keys, ", "))
}
