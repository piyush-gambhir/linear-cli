package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/parser"

	"github.com/piyush-gambhir/linear-cli/cli-go/internal/client"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/output"
)

func newNotificationCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "notification", Aliases: []string{"notifications", "inbox"}, Short: "Read and triage your Linear inbox"}
	var (
		limit       int
		all, unread bool
		archived    bool
	)
	list := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List your inbox notifications, newest first", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ns, err := lc.Notifications(archived, effectiveLimit(limit, all))
			if err != nil {
				return err
			}
			if unread {
				kept := ns[:0]
				for _, n := range ns {
					if n.ReadAt == "" {
						kept = append(kept, n)
					}
				}
				ns = kept
			}
			return render(ns, &output.TableDef{
				Headers: []string{"", "WHEN", "TYPE", "FROM", "ABOUT", "ID"},
				RowFunc: func(item any) []string {
					n := item.(client.Notification)
					mark := ""
					if n.ReadAt == "" {
						mark = "•"
					}
					about := "-"
					switch {
					case n.Issue != nil:
						about = n.Issue.Identifier + " " + truncate(n.Issue.Title, 50)
					case n.Project != nil:
						about = n.Project.Name
					}
					return []string{mark, shortDate(n.CreatedAt), n.Type, userName(n.Actor), about, n.ID}
				},
			})
		},
	}
	addListFlags(list, &limit, &all, 30)
	list.Flags().BoolVar(&unread, "unread", false, "Only unread notifications")
	list.Flags().BoolVar(&archived, "include-archived", false, "Include archived notifications")
	cmd.AddCommand(list)
	for _, read := range []bool{true, false} {
		read := read
		use := map[bool]string{true: "read", false: "unread"}[read]
		cmd.AddCommand(mutating(&cobra.Command{
			Use: use + " <notification-id>...", Short: "Mark notifications " + use, Args: cobra.MinimumNArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				var at any
				if read {
					at = time.Now().UTC().Format(time.RFC3339)
				}
				for _, id := range args {
					if err := lc.UpdateNotification(id, map[string]any{"readAt": at}); err != nil {
						return err
					}
				}
				info("Marked %d notification(s) %s", len(args), use)
				return printResult("marked "+use, map[string]any{"notification_ids": args})
			},
		}))
	}
	cmd.AddCommand(mutating(&cobra.Command{
		Use: "archive <notification-id>...", Short: "Archive notifications", Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, id := range args {
				if err := lc.ArchiveNotification(id); err != nil {
					return err
				}
			}
			info("Archived %d notification(s)", len(args))
			return printResult("archived", map[string]any{"notification_ids": args})
		},
	}))
	return cmd
}

var webhookTable = &output.TableDef{
	Headers: []string{"LABEL", "URL", "ENABLED", "RESOURCES", "TEAM", "ID"},
	RowFunc: func(item any) []string {
		w := item.(client.Webhook)
		team := "all public"
		if w.Team != nil {
			team = w.Team.Key
		} else if !w.AllPublicTeams {
			team = "-"
		}
		return []string{dash(w.Label), truncate(w.URL, 50), fmt.Sprint(w.Enabled), strings.Join(w.ResourceTypes, ","), team, w.ID}
	},
}

func newWebhookCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "webhook", Aliases: []string{"webhooks"}, Short: "Manage webhooks (admin)",
		Long: `Manage webhooks. Needs a workspace admin, and Linear's admin scope: an API key,
or an OAuth login made with 'linear auth login --scopes read,write,admin'.

Linear signs each delivery with the Linear-Signature header:
a hex HMAC-SHA256 of the raw body keyed with the webhook's secret.

Resource types: Attachment, Comment, Customer, CustomerNeed, Cycle, Document,
Initiative, InitiativeUpdate, Issue, IssueLabel, IssueSLA, Project,
ProjectLabel, ProjectUpdate, Reaction, Release, ReleaseNote, User.`,
	}
	cmd.AddCommand(&cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List webhooks", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ws, err := lc.Webhooks(0)
			if err != nil {
				return err
			}
			return render(ws, webhookTable)
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use: "get <webhook-id>", Short: "Show a webhook", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			w, err := lc.Webhook(args[0])
			if err != nil {
				return err
			}
			if machineOutput() {
				return render(w, nil)
			}
			return renderOne(w, webhookTable)
		},
	})
	var (
		url, label, secret string
		resources          []string
		allTeams, disabled bool
		enable             bool
	)
	create := mutating(&cobra.Command{
		Use: "create", Short: "Create a webhook for a team (--team) or all public teams", Args: cobra.NoArgs,
		Example: `  linear webhook create --url https://example.com/hooks/linear --resource Issue --resource Comment --team ENG
  linear webhook create --url https://example.com/hook --resource Project --all-public-teams`,
		RunE: func(cmd *cobra.Command, args []string) error {
			input := map[string]any{"url": url, "resourceTypes": splitList(resources), "enabled": !disabled}
			if label != "" {
				input["label"] = label
			}
			if secret != "" {
				input["secret"] = secret
			}
			if allTeams {
				input["allPublicTeams"] = true
			} else {
				t, err := resolveTeam("")
				if err != nil {
					return fmt.Errorf("pass --team or --all-public-teams: %w", err)
				}
				input["teamId"] = t.ID
			}
			w, err := lc.CreateWebhook(input)
			if err != nil {
				return err
			}
			info("Created webhook %s", w.ID)
			if w.Secret != "" && !machineOutput() {
				info("Signing secret (shown once): %s", w.Secret)
			}
			if machineOutput() {
				return render(w, nil)
			}
			return renderOne(w, webhookTable)
		},
	})
	create.Flags().StringVar(&url, "url", "", "HTTPS endpoint (required)")
	create.Flags().StringArrayVar(&resources, "resource", nil, "Resource type to receive (repeatable, required)")
	create.Flags().StringVar(&label, "label", "", "Label")
	create.Flags().StringVar(&secret, "secret", "", "Signing secret (generated if omitted)")
	create.Flags().BoolVar(&allTeams, "all-public-teams", false, "Receive events from all public teams")
	create.Flags().BoolVar(&disabled, "disabled", false, "Create it paused")
	_ = create.MarkFlagRequired("url")
	_ = create.MarkFlagRequired("resource")
	cmd.AddCommand(create)

	upd := mutating(&cobra.Command{
		Use: "update <webhook-id>", Short: "Change a webhook (url, label, resources, enabled)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			input := map[string]any{}
			if changed(cmd, "url") {
				input["url"] = url
			}
			if changed(cmd, "label") {
				input["label"] = label
			}
			if changed(cmd, "resource") {
				input["resourceTypes"] = splitList(resources)
			}
			if changed(cmd, "secret") {
				input["secret"] = secret
			}
			if changed(cmd, "enabled") {
				input["enabled"] = enable
			}
			if len(input) == 0 {
				return fmt.Errorf("nothing to change")
			}
			w, err := lc.UpdateWebhook(args[0], input)
			if err != nil {
				return err
			}
			info("Updated webhook %s", w.ID)
			return renderOne(w, webhookTable)
		},
	})
	upd.Flags().StringVar(&url, "url", "", "New endpoint")
	upd.Flags().StringVar(&label, "label", "", "New label")
	upd.Flags().StringArrayVar(&resources, "resource", nil, "Replace the resource types (repeatable)")
	upd.Flags().StringVar(&secret, "secret", "", "Replace the signing secret")
	upd.Flags().BoolVar(&enable, "enabled", true, "Enable (--enabled=false pauses delivery)")
	cmd.AddCommand(upd)
	cmd.AddCommand(deleteCmd("webhook", "Delete a webhook", func(id string) error { return lc.DeleteWebhook(id) }))
	return cmd
}

func splitList(vals []string) []string {
	var out []string
	for _, v := range vals {
		for _, p := range strings.Split(v, ",") {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

func newAPICmd() *cobra.Command {
	var (
		vars     []string
		varsJSON string
		paginate string
		limit    int
	)
	c := &cobra.Command{
		Use:     "api <query | @file | ->",
		Aliases: []string{"graphql", "gql"},
		Short:   "Run a raw GraphQL query or mutation against Linear's API",
		Long: `Run any GraphQL document against https://api.linear.app/graphql with your
login, and print the JSON response. The document comes from the argument,
a file (@query.graphql), or stdin (-).

Variables: --var key=value (numbers, true/false and null are typed; prefix
the value with : to force a string, e.g. --var id=:123), or --vars '{"json":1}'.

Mutations are blocked in read-only mode. A response with errors exits 1 and
still prints the data and errors.

--paginate <path> follows a connection's cursors (the query must take
$first: Int and $after: String) and prints the collected nodes as one array.

Schema reference: https://studio.apollographql.com/public/Linear-API/variant/current/schema/reference

Examples:
  linear api 'query { viewer { id name email } }'
  linear api 'query($id: String!) { issue(id: $id) { title state { name } } }' --var id=ENG-123
  linear api @query.graphql --vars '{"team":"ENG"}'
  linear api 'query($first: Int, $after: String) { issues(first: $first, after: $after) { nodes { identifier } pageInfo { hasNextPage endCursor } } }' --paginate issues --limit 500`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			doc, err := readDocument(args[0])
			if err != nil {
				return err
			}
			parsed, perr := parser.ParseQuery(&ast.Source{Input: doc})
			if perr != nil {
				return fmt.Errorf("parsing the GraphQL document: %v", perr)
			}
			for _, op := range parsed.Operations {
				if op.Operation == ast.Mutation && readOnlyActive() {
					return fmt.Errorf("this document contains a mutation, which is blocked in read-only mode")
				}
				if op.Operation == ast.Subscription {
					return fmt.Errorf("subscriptions are not supported")
				}
			}
			variables := map[string]any{}
			if varsJSON != "" {
				if err := json.Unmarshal([]byte(varsJSON), &variables); err != nil {
					return fmt.Errorf("--vars is not a JSON object: %w", err)
				}
			}
			for _, v := range vars {
				k, val, ok := strings.Cut(v, "=")
				if !ok {
					return fmt.Errorf("--var %q must be key=value", v)
				}
				variables[k] = typedValue(val)
			}
			if paginate != "" {
				nodes, err := client.Paginate[json.RawMessage](lc, doc, variables, strings.Split(paginate, "."), limit)
				if err != nil {
					return err
				}
				return output.Print(os.Stdout, output.FormatJSON, nodes, nil)
			}
			idempotent := true
			for _, op := range parsed.Operations {
				if op.Operation == ast.Mutation {
					idempotent = false
				}
			}
			resp, err := lc.Do(doc, variables, idempotent)
			if err != nil {
				return err
			}
			format := outFormat
			if format == output.FormatTable {
				format = output.FormatJSON
			}
			if err := output.Print(os.Stdout, format, resp, nil); err != nil {
				return err
			}
			if len(resp.Errors) > 0 {
				return &client.APIError{StatusCode: 200, Errors: resp.Errors}
			}
			return nil
		},
	}
	c.Flags().StringArrayVarP(&vars, "var", "f", nil, "Variable key=value (repeatable)")
	c.Flags().StringVar(&varsJSON, "vars", "", "Variables as a JSON object")
	c.Flags().StringVar(&paginate, "paginate", "", "Dot path to a connection to page through, e.g. issues or team.issues")
	c.Flags().IntVar(&limit, "limit", 0, "With --paginate: stop after this many nodes (0 = all)")
	c.Annotations = map[string]string{"mutates": "conditional"}
	return c
}

func readDocument(arg string) (string, error) {
	switch {
	case arg == "-":
		b, err := io.ReadAll(os.Stdin)
		return string(b), err
	case strings.HasPrefix(arg, "@"):
		b, err := os.ReadFile(arg[1:])
		return string(b), err
	default:
		return arg, nil
	}
}

func typedValue(s string) any {
	if strings.HasPrefix(s, ":") {
		return s[1:]
	}
	switch s {
	case "true":
		return true
	case "false":
		return false
	case "null":
		return nil
	}
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return i
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	return s
}
