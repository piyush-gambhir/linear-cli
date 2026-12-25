package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/piyush-gambhir/linear-cli/cli-go/internal/client"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/output"
)

func newCommentCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "comment", Aliases: []string{"comments"}, Short: "Get, edit, resolve and delete comments (add them with 'linear issue comment')"}
	cmd.AddCommand(&cobra.Command{
		Use: "get <comment-id>", Short: "Show a comment", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := lc.Comment(args[0])
			if err != nil {
				return err
			}
			if machineOutput() {
				return render(c, nil)
			}
			fmt.Printf("%s on %s, %s\n\n%s\n", userName(c.User), issueIDOf(c.Issue), shortDate(c.CreatedAt), c.Body)
			return nil
		},
	})
	var body, bodyFile string
	upd := mutating(&cobra.Command{
		Use: "update <comment-id>", Aliases: []string{"edit"}, Short: "Replace a comment's body", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			text, ok, err := readText(body, bodyFile)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("pass the new body with -b or -F")
			}
			c, err := lc.UpdateComment(args[0], text)
			if err != nil {
				return err
			}
			info("Updated comment %s", c.ID)
			return renderOne(c, commentTable)
		},
	})
	upd.Flags().StringVarP(&body, "body", "b", "", "New text in Markdown (\"-\" reads stdin)")
	upd.Flags().StringVarP(&bodyFile, "body-file", "F", "", "Read the new text from a file")
	cmd.AddCommand(upd)
	for _, resolve := range []bool{true, false} {
		resolve := resolve
		use := map[bool]string{true: "resolve", false: "unresolve"}[resolve]
		cmd.AddCommand(mutating(&cobra.Command{
			Use: use + " <comment-id>", Short: strings.ToUpper(use[:1]) + use[1:] + " a comment thread", Args: cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				c, err := lc.ResolveComment(args[0], resolve)
				if err != nil {
					return err
				}
				info("%sd comment %s", strings.ToUpper(use[:1])+use[1:], c.ID)
				return renderOne(c, commentTable)
			},
		}))
	}
	cmd.AddCommand(deleteCmd("comment", "Delete a comment", func(id string) error { return lc.DeleteComment(id) }))
	return cmd
}

func issueIDOf(r *client.IssueRef) string {
	if r == nil {
		return "-"
	}
	return r.Identifier
}

// deleteCmd builds "delete <id>" with a --yes confirmation.
func deleteCmd(noun, short string, del func(string) error) *cobra.Command {
	var yes bool
	c := mutating(&cobra.Command{
		Use: "delete <" + noun + "-id>", Short: short, Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := confirm("Delete "+noun+" "+args[0]+"?", yes); err != nil {
				return err
			}
			if err := del(args[0]); err != nil {
				return err
			}
			info("Deleted %s %s", noun, args[0])
			return printResult("deleted", map[string]any{noun: args[0]})
		},
	})
	c.Flags().BoolVarP(&yes, "yes", "y", false, "Skip the confirmation prompt")
	return c
}

var teamTable = &output.TableDef{
	Headers: []string{"KEY", "NAME", "ISSUES", "CYCLES", "PRIVATE", "ID"},
	RowFunc: func(item any) []string {
		t := item.(client.Team)
		return []string{t.Key, t.Name, fmt.Sprint(int(t.IssueCount)), fmt.Sprint(t.CyclesEnabled), fmt.Sprint(t.Private), t.ID}
	},
}

func newTeamCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "team", Aliases: []string{"teams"}, Short: "List teams and their members"}
	var archived bool
	list := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List teams you can see", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			teams, err := lc.Teams(nil, archived, 0)
			if err != nil {
				return err
			}
			return render(teams, teamTable)
		},
	}
	list.Flags().BoolVar(&archived, "include-archived", false, "Include archived teams")
	cmd.AddCommand(list)
	cmd.AddCommand(&cobra.Command{
		Use: "get [team]", Aliases: []string{"view"}, Short: "Show a team (default team if omitted)", Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref := ""
			if len(args) == 1 {
				ref = args[0]
			}
			t, err := resolveTeam(ref)
			if err != nil {
				return err
			}
			if machineOutput() {
				return render(t, nil)
			}
			return renderOne(t, teamTable)
		},
	})
	var limit int
	var all bool
	members := &cobra.Command{
		Use: "members [team]", Short: "List a team's members", Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref := ""
			if len(args) == 1 {
				ref = args[0]
			}
			t, err := resolveTeam(ref)
			if err != nil {
				return err
			}
			us, err := lc.TeamMembers(t.ID, effectiveLimit(limit, all))
			if err != nil {
				return err
			}
			return render(us, userTable)
		},
	}
	addListFlags(members, &limit, &all, 250)
	cmd.AddCommand(members)
	return cmd
}

func newUserCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "user", Aliases: []string{"users"}, Short: "List and look up workspace users"}
	var (
		limit    int
		all      bool
		disabled bool
		query    string
	)
	list := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List users (filter with --query)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			var filter map[string]any
			if query != "" {
				filter = map[string]any{"or": []any{
					map[string]any{"displayName": map[string]any{"containsIgnoreCase": query}},
					map[string]any{"name": map[string]any{"containsIgnoreCase": query}},
					map[string]any{"email": map[string]any{"containsIgnoreCase": query}},
				}}
			}
			us, err := lc.Users(filter, disabled, effectiveLimit(limit, all))
			if err != nil {
				return err
			}
			return render(us, userTable)
		},
	}
	addListFlags(list, &limit, &all, 250)
	list.Flags().BoolVar(&disabled, "include-disabled", false, "Include deactivated users")
	list.Flags().StringVar(&query, "query", "", "Match name, display name or email")
	cmd.AddCommand(list)
	cmd.AddCommand(&cobra.Command{
		Use: "get <user>", Short: "Show a user (@me, email, name or id)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			u, id, err := resolveUserRecord(args[0])
			if err != nil {
				return err
			}
			if id == "" {
				return fmt.Errorf("name a user")
			}
			if u == nil {
				u, err = lc.User(id)
				if err != nil {
					return err
				}
			}
			return render(u, userTable)
		},
	})
	return cmd
}

func newStateCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "state", Aliases: []string{"states"}, Short: "List workflow states"}
	cmd.AddCommand(&cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List a team's workflow states in board order", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			t, err := resolveTeam("")
			if err != nil {
				return err
			}
			states, err := teamStates(t.ID)
			if err != nil {
				return err
			}
			sortStates(states)
			return render(states, &output.TableDef{
				Headers: []string{"NAME", "TYPE", "COLOR", "ID"},
				RowFunc: func(item any) []string {
					s := item.(client.WorkflowState)
					return []string{s.Name, s.Type, s.Color, s.ID}
				},
			})
		},
	})
	return cmd
}

func sortStates(states []client.WorkflowState) {
	order := map[string]int{"triage": 0, "backlog": 1, "unstarted": 2, "started": 3, "completed": 4, "canceled": 5}
	for i := 1; i < len(states); i++ {
		for j := i; j > 0; j-- {
			a, b := states[j-1], states[j]
			if order[a.Type] > order[b.Type] || (order[a.Type] == order[b.Type] && a.Position > b.Position) {
				states[j-1], states[j] = b, a
			}
		}
	}
}

var labelTable = &output.TableDef{
	Headers: []string{"NAME", "TEAM", "GROUP", "COLOR", "ID"},
	RowFunc: func(item any) []string {
		l := item.(client.Label)
		team, group := "workspace", "-"
		if l.Team != nil {
			team = l.Team.Key
		}
		if l.Parent != nil {
			group = l.Parent.Name
		}
		if l.IsGroup {
			group = "(group)"
		}
		return []string{l.Name, team, group, l.Color, l.ID}
	},
}

func newLabelCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "label", Aliases: []string{"labels"}, Short: "Manage issue labels"}
	var teamOnly, workspaceOnly bool
	list := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List workspace labels and the default team's labels", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			var filter map[string]any
			switch {
			case workspaceOnly:
				filter = map[string]any{"team": map[string]any{"null": true}}
			case teamOnly || cmd.Flags().Changed("team") || defaultTeamRef() != "":
				t, err := resolveTeam("")
				if err != nil {
					return err
				}
				filter = map[string]any{"or": []any{
					map[string]any{"team": map[string]any{"id": map[string]any{"eq": t.ID}}},
					map[string]any{"team": map[string]any{"null": true}},
				}}
				if teamOnly {
					filter = map[string]any{"team": map[string]any{"id": map[string]any{"eq": t.ID}}}
				}
			}
			ls, err := lc.Labels(filter, false, 0)
			if err != nil {
				return err
			}
			return render(ls, labelTable)
		},
	}
	list.Flags().BoolVar(&teamOnly, "team-only", false, "Only the team's own labels")
	list.Flags().BoolVar(&workspaceOnly, "workspace-only", false, "Only workspace-wide labels")
	cmd.AddCommand(list)

	var (
		color, desc, parent, name string
		workspace                 bool
	)
	create := mutating(&cobra.Command{
		Use: "create <name>", Short: "Create a label in the default team (or --workspace)", Args: cobra.ExactArgs(1),
		Example: "  linear label create regression --color '#EB5757' --team ENG\n  linear label create customer --workspace",
		RunE: func(cmd *cobra.Command, args []string) error {
			input := map[string]any{"name": args[0]}
			if !workspace {
				t, err := resolveTeam("")
				if err != nil {
					return err
				}
				input["teamId"] = t.ID
			}
			if color != "" {
				input["color"] = color
			}
			if desc != "" {
				input["description"] = desc
			}
			if parent != "" {
				ids, err := resolveLabelGroup(parent)
				if err != nil {
					return err
				}
				input["parentId"] = ids
			}
			l, err := lc.CreateLabel(input)
			if err != nil {
				return err
			}
			rememberLabel(l)
			info("Created label %s", l.Name)
			return renderOne(l, labelTable)
		},
	})
	create.Flags().StringVar(&color, "color", "", "Hex color, e.g. #EB5757")
	create.Flags().StringVar(&desc, "description", "", "Description")
	create.Flags().StringVar(&parent, "group", "", "Label group (parent) name or id")
	create.Flags().BoolVar(&workspace, "workspace", false, "Create a workspace-wide label instead of a team label")
	cmd.AddCommand(create)

	upd := mutating(&cobra.Command{
		Use: "update <label-id>", Short: "Rename or recolor a label", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			input := map[string]any{}
			if changed(cmd, "name") {
				input["name"] = name
			}
			if changed(cmd, "color") {
				input["color"] = color
			}
			if changed(cmd, "description") {
				input["description"] = desc
			}
			if len(input) == 0 {
				return fmt.Errorf("pass --name, --color or --description")
			}
			l, err := lc.UpdateLabel(args[0], input)
			if err != nil {
				return err
			}
			rememberLabel(l)
			info("Updated label %s", l.Name)
			return renderOne(l, labelTable)
		},
	})
	upd.Flags().StringVar(&name, "name", "", "New name")
	upd.Flags().StringVar(&color, "color", "", "New hex color")
	upd.Flags().StringVar(&desc, "description", "", "New description")
	cmd.AddCommand(upd)
	cmd.AddCommand(deleteCmd("label", "Delete a label", func(id string) error { return lc.DeleteLabel(id) }))
	return cmd
}

func resolveLabelGroup(ref string) (string, error) {
	if isUUID(ref) {
		return ref, nil
	}
	ls, err := lc.Labels(map[string]any{"name": map[string]any{"eqIgnoreCase": ref}, "isGroup": map[string]any{"eq": true}}, false, 5)
	if err != nil {
		return "", err
	}
	if len(ls) == 0 {
		return "", fmt.Errorf("label group %q not found", ref)
	}
	return ls[0].ID, nil
}

var cycleTable = &output.TableDef{
	Headers: []string{"NUMBER", "NAME", "STARTS", "ENDS", "PROGRESS", "STATUS", "ID"},
	RowFunc: func(item any) []string {
		c := item.(client.Cycle)
		status := "past"
		switch {
		case c.IsActive:
			status = "active"
		case c.IsFuture:
			status = "upcoming"
		}
		return []string{fmt.Sprint(int(c.Number)), dash(c.Name), shortDate(c.StartsAt), shortDate(c.EndsAt), fmt.Sprintf("%.0f%%", c.Progress*100), status, c.ID}
	},
}

func newCycleCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "cycle", Aliases: []string{"cycles", "sprint"}, Short: "List cycles and their issues"}
	var (
		limit    int
		all      bool
		upcoming bool
		past     bool
	)
	list := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List the default team's cycles, newest first", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			t, err := resolveTeam("")
			if err != nil {
				return err
			}
			filter := map[string]any{"team": map[string]any{"id": map[string]any{"eq": t.ID}}}
			if upcoming {
				filter["isFuture"] = map[string]any{"eq": true}
			}
			if past {
				filter["isPast"] = map[string]any{"eq": true}
			}
			cs, err := lc.Cycles(filter, false, 0)
			if err != nil {
				return err
			}
			for i := 0; i < len(cs); i++ {
				for j := i + 1; j < len(cs); j++ {
					if cs[j].Number > cs[i].Number {
						cs[i], cs[j] = cs[j], cs[i]
					}
				}
			}
			if l := effectiveLimit(limit, all); l > 0 && len(cs) > l {
				cs = cs[:l]
			}
			return render(cs, cycleTable)
		},
	}
	addListFlags(list, &limit, &all, 10)
	list.Flags().BoolVar(&upcoming, "upcoming", false, "Only future cycles")
	list.Flags().BoolVar(&past, "past", false, "Only past cycles")
	cmd.AddCommand(list)
	cmd.AddCommand(&cobra.Command{
		Use: "get [cycle]", Aliases: []string{"view", "current"}, Short: "Show a cycle: current (default), next, previous, a number or id", Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cy, err := cycleArg(args)
			if err != nil {
				return err
			}
			if machineOutput() {
				return render(cy, nil)
			}
			return renderOne(cy, cycleTable)
		},
	})
	var f issueFilterFlags
	var ilimit int
	var iall bool
	issues := &cobra.Command{
		Use: "issues [cycle]", Short: "List a cycle's issues (current cycle by default; includes done issues)", Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cy, err := cycleArg(args)
			if err != nil {
				return err
			}
			if !changed(cmd, "include-done") {
				f.includeDone = true
			}
			filter, _, err := f.build(cmd, false)
			if err != nil {
				return err
			}
			filter["cycle"] = map[string]any{"id": map[string]any{"eq": cy.ID}}
			is, err := lc.Issues(client.IssueListOptions{Filter: filter, Limit: effectiveLimit(ilimit, iall)})
			if err != nil {
				return err
			}
			return render(is, issueTable)
		},
	}
	f.register(issues, false)
	_ = issues.Flags().MarkHidden("cycle")
	addListFlags(issues, &ilimit, &iall, 250)
	cmd.AddCommand(issues)
	return cmd
}

func cycleArg(args []string) (*client.Cycle, error) {
	ref := "current"
	if len(args) == 1 {
		ref = args[0]
	}
	if isUUID(ref) {
		return lc.Cycle(ref)
	}
	t, err := resolveTeam("")
	if err != nil {
		return nil, err
	}
	return resolveCycle(t.ID, ref)
}

var projectTable = &output.TableDef{
	Headers: []string{"NAME", "STATUS", "LEAD", "PROGRESS", "TARGET", "TEAMS", "SLUG"},
	RowFunc: func(item any) []string {
		p := item.(client.Project)
		status := p.State
		if p.Status != nil {
			status = p.Status.Name
		}
		var teams []string
		for _, t := range p.Teams {
			teams = append(teams, t.Key)
		}
		return []string{truncate(p.Name, 40), dash(status), userName(p.Lead), fmt.Sprintf("%.0f%%", p.Progress*100), dash(p.TargetDate), dash(strings.Join(teams, ",")), p.SlugID}
	},
}

func newProjectCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "project", Aliases: []string{"projects"}, Short: "List, view, create and change projects"}
	var (
		limit                   int
		all, archived, mineOnly bool
		status, lead            string
	)
	list := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List projects (filter by --team, --status, --lead)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			filter := map[string]any{}
			if cmd.Flags().Changed("team") {
				t, err := resolveTeam("")
				if err != nil {
					return err
				}
				filter["accessibleTeams"] = map[string]any{"some": map[string]any{"id": map[string]any{"eq": t.ID}}}
			}
			if status != "" {
				filter["status"] = map[string]any{"or": []any{
					map[string]any{"name": map[string]any{"eqIgnoreCase": status}},
					map[string]any{"type": map[string]any{"eq": strings.ToLower(status)}},
				}}
			}
			if mineOnly {
				lead = "@me"
			}
			if lead != "" {
				if strings.EqualFold(lead, "@me") {
					filter["lead"] = map[string]any{"isMe": map[string]any{"eq": true}}
				} else {
					id, err := resolveUser(lead)
					if err != nil {
						return err
					}
					filter["lead"] = map[string]any{"id": map[string]any{"eq": id}}
				}
			}
			ps, err := lc.Projects(filter, "updatedAt", archived, effectiveLimit(limit, all))
			if err != nil {
				return err
			}
			return render(ps, projectTable)
		},
	}
	addListFlags(list, &limit, &all, 50)
	list.Flags().BoolVar(&archived, "include-archived", false, "Include archived projects")
	list.Flags().StringVar(&status, "status", "", "Status name or type (backlog, planned, started, paused, completed, canceled)")
	list.Flags().StringVar(&lead, "lead", "", "Lead: @me, email or name")
	list.Flags().BoolVar(&mineOnly, "mine", false, "Only projects you lead")
	cmd.AddCommand(list)

	cmd.AddCommand(&cobra.Command{
		Use: "get <project>", Aliases: []string{"view"}, Short: "Show a project (name, id, slug or URL)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, detailed, err := resolveProjectDetail(args[0])
			if err != nil {
				return err
			}
			if !detailed {
				p, err = lc.Project(p.ID)
				if err != nil {
					return err
				}
			}
			if machineOutput() {
				return render(p, nil)
			}
			printProject(p)
			return nil
		},
	})

	var f issueFilterFlags
	var ilimit int
	var iall bool
	issues := &cobra.Command{
		Use: "issues <project>", Short: "List a project's issues (open ones unless --include-done)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectID, err := projectIDFor(args[0])
			if err != nil {
				return err
			}
			filter, _, err := f.build(cmd, false)
			if err != nil {
				return err
			}
			is, err := lc.ProjectIssues(projectID, filter, effectiveLimit(ilimit, iall))
			if err != nil {
				return err
			}
			return render(is, issueTable)
		},
	}
	f.register(issues, false)
	_ = issues.Flags().MarkHidden("project")
	addListFlags(issues, &ilimit, &iall, 250)
	cmd.AddCommand(issues)

	cmd.AddCommand(newProjectWriteCmd(false), newProjectWriteCmd(true))
	cmd.AddCommand(&cobra.Command{
		Use:   "statuses",
		Short: "List the workspace's project statuses (for --status)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			sts, err := lc.ProjectStatuses()
			if err != nil {
				return err
			}
			return render(sts, &output.TableDef{
				Headers: []string{"NAME", "TYPE", "ID"},
				RowFunc: func(item any) []string {
					s := item.(client.ProjectStatus)
					return []string{s.Name, s.Type, s.ID}
				},
			})
		},
	})
	for _, archive := range []bool{true, false} {
		archive := archive
		use := map[bool]string{true: "archive", false: "unarchive"}[archive]
		cmd.AddCommand(mutating(&cobra.Command{
			Use: use + " <project>", Short: strings.ToUpper(use[:1]) + use[1:] + " a project", Args: cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				p, err := resolveProject(args[0])
				if err != nil {
					return err
				}
				if err := lc.ArchiveProject(p.ID, archive); err != nil {
					return err
				}
				info("%sd project %s", strings.ToUpper(use[:1])+use[1:], p.Name)
				return printResult(use+"d", map[string]any{"project_id": p.ID, "name": p.Name})
			},
		}))
	}
	cmd.AddCommand(deleteCmd("project", "Move a project to the trash", func(ref string) error {
		id := strings.TrimSpace(ref)
		if !isUUID(id) {
			p, err := resolveProject(ref)
			if err != nil {
				return err
			}
			id = p.ID
		}
		return lc.DeleteProject(id)
	}))
	return cmd
}

func printProject(p *client.Project) {
	w := os.Stdout
	fmt.Fprintf(w, "%s\n\n", p.Name)
	if p.Status != nil {
		kv(w, "Status", p.Status.Name)
	}
	kv(w, "Health", p.Health)
	kv(w, "Priority", p.PriorityLabel)
	if p.Lead != nil {
		kv(w, "Lead", userName(p.Lead))
	}
	kv(w, "Progress", fmt.Sprintf("%.0f%%", p.Progress*100))
	kv(w, "Start", p.StartDate)
	kv(w, "Target", p.TargetDate)
	var teams []string
	for _, t := range p.Teams {
		teams = append(teams, t.Key)
	}
	kv(w, "Teams", strings.Join(teams, ", "))
	var members []string
	for _, m := range p.Members {
		members = append(members, userName(&m))
	}
	kv(w, "Members", strings.Join(members, ", "))
	kv(w, "URL", p.URL)
	kv(w, "ID", p.ID)
	if p.Description != "" {
		fmt.Fprintf(w, "\n%s\n", p.Description)
	}
	if p.Content != nil && strings.TrimSpace(*p.Content) != "" {
		fmt.Fprintf(w, "\n%s\n", strings.TrimSpace(*p.Content))
	}
	if len(p.Milestones) > 0 {
		fmt.Fprintf(w, "\nMilestones:\n")
		for _, m := range p.Milestones {
			fmt.Fprintf(w, "  %-30s %-10s %3.0f%%\n", m.Name, dash(m.TargetDate), m.Progress*100)
		}
	}
}

func newProjectWriteCmd(update bool) *cobra.Command {
	var (
		name, desc, content, contentFile, lead, status, priority, start, target, color, icon string
		teams, members                                                                       []string
	)
	use, short := "create", "Create a project"
	args := cobra.NoArgs
	if update {
		use, short, args = "update <project>", "Change a project's fields (only the flags you pass)", cobra.ExactArgs(1)
	}
	c := mutating(&cobra.Command{
		Use: use, Short: short, Args: args,
		Example: map[bool]string{
			false: `  linear project create --name "API v2" --team ENG --lead @me --target 2027-03-31
  linear project create --name "Launch" --team APP --team WEB --content-file brief.md`,
			true: `  linear project update "API v2" --status started --target 2027-04-15
  linear project update api-v2-8c1e5f0e9d1a --content-file brief.md`,
		}[update],
		RunE: func(cmd *cobra.Command, a []string) error {
			input := map[string]any{}
			if changed(cmd, "name") {
				input["name"] = name
			}
			if changed(cmd, "description") {
				input["description"] = desc
			}
			if changed(cmd, "content", "content-file") {
				text, _, err := readText(content, contentFile)
				if err != nil {
					return err
				}
				input["content"] = text
			}
			if changed(cmd, "lead") && !changed(cmd, "member") {
				id, err := resolveUser(lead)
				if err != nil {
					return err
				}
				input["leadId"] = nilIfEmpty(id)
			}
			if changed(cmd, "priority") {
				p, err := parsePriority(priority)
				if err != nil {
					return err
				}
				input["priority"] = p
			}
			for flag, field := range map[string]string{"start": "startDate", "target": "targetDate", "color": "color", "icon": "icon"} {
				if changed(cmd, flag) {
					v := map[string]string{"start": start, "target": target, "color": color, "icon": icon}[flag]
					input[field] = nilIfEmpty(strings.TrimSpace(map[bool]string{true: "", false: v}[isNone(v)]))
				}
			}
			if changed(cmd, "status") {
				id, err := resolveProjectStatus(status)
				if err != nil {
					return err
				}
				input["statusId"] = id
			}
			if changed(cmd, "member") {
				refs := members
				if changed(cmd, "lead") {
					refs = append([]string{lead}, members...)
				}
				ids, err := resolveUsers(refs)
				if err != nil {
					return err
				}
				if changed(cmd, "lead") {
					input["leadId"] = nilIfEmpty(ids[0])
					ids = ids[1:]
				}
				input["memberIds"] = ids
			}
			if changed(cmd, "team") || len(teams) > 0 || !update {
				refs := teams
				if len(refs) == 0 {
					refs = []string{""}
				}
				resolvedTeams, err := resolveTeams(refs)
				if err != nil {
					return err
				}
				ids := make([]string, len(resolvedTeams))
				for i, t := range resolvedTeams {
					ids[i] = t.ID
				}
				input["teamIds"] = ids
			}
			var p *client.Project
			var err error
			if update {
				if len(input) == 0 {
					return fmt.Errorf("nothing to change; pass at least one field flag")
				}
				targetID, rerr := projectIDFor(a[0])
				if rerr != nil {
					return rerr
				}
				p, err = lc.UpdateProject(targetID, input)
			} else {
				if name == "" {
					return fmt.Errorf("--name is required")
				}
				p, err = lc.CreateProject(input)
			}
			if err != nil {
				return err
			}
			remember("project", p.Name, p.ID, "")
			info("%s project %s %s", map[bool]string{false: "Created", true: "Updated"}[update], p.Name, p.URL)
			if machineOutput() {
				return render(p, nil)
			}
			return renderOne(p, projectTable)
		},
	})
	fl := c.Flags()
	fl.StringVar(&name, "name", "", "Name")
	fl.StringVar(&desc, "description", "", "Short summary")
	fl.StringVar(&content, "content", "", "Overview in Markdown (\"-\" reads stdin)")
	fl.StringVar(&contentFile, "content-file", "", "Read the overview from a file")
	fl.StringVar(&lead, "lead", "", "Lead: @me, email or name (none to clear)")
	fl.StringVar(&status, "status", "", "Status name or type (backlog, planned, started, paused, completed, canceled)")
	fl.StringVar(&priority, "priority", "", "Priority: urgent, high, medium, low, none")
	fl.StringVar(&start, "start", "", "Start date YYYY-MM-DD (none to clear)")
	fl.StringVar(&target, "target", "", "Target date YYYY-MM-DD (none to clear)")
	fl.StringVar(&color, "color", "", "Hex color")
	fl.StringVar(&icon, "icon", "", "Icon name or emoji")
	fl.StringArrayVar(&teams, "teams", nil, "Team key (repeatable; replaces the set on update). Defaults to the default team on create")
	fl.StringArrayVar(&members, "member", nil, "Member: email or name (repeatable; replaces the set)")
	return c
}

func resolveProjectStatus(ref string) (string, error) {
	if isUUID(ref) {
		return ref, nil
	}
	sts, err := lc.ProjectStatuses()
	if err != nil {
		return "", err
	}
	for _, s := range sts {
		if strings.EqualFold(s.Name, ref) {
			return s.ID, nil
		}
	}
	for _, s := range sts {
		if strings.EqualFold(s.Type, ref) {
			return s.ID, nil
		}
	}
	var names []string
	for _, s := range sts {
		names = append(names, s.Name)
	}
	return "", fmt.Errorf("project status %q not found; statuses: %s", ref, strings.Join(names, ", "))
}

var milestoneTable = &output.TableDef{
	Headers: []string{"NAME", "TARGET", "PROGRESS", "STATUS", "ID"},
	RowFunc: func(item any) []string {
		m := item.(client.Milestone)
		return []string{m.Name, dash(m.TargetDate), fmt.Sprintf("%.0f%%", m.Progress*100), dash(m.Status), m.ID}
	},
}

func newMilestoneCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "milestone", Aliases: []string{"milestones"}, Short: "Manage project milestones"}
	var project string
	list := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List a project's milestones", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			projectID, err := projectIDFor(project)
			if err != nil {
				return err
			}
			ms, err := lc.Milestones(projectID, 0)
			if err != nil {
				return err
			}
			return render(ms, milestoneTable)
		},
	}
	list.Flags().StringVarP(&project, "project", "p", "", "Project name, id or URL (required)")
	_ = list.MarkFlagRequired("project")
	cmd.AddCommand(list)

	var name, desc, target, cproject string
	create := mutating(&cobra.Command{
		Use: "create", Short: "Create a milestone in a project", Args: cobra.NoArgs,
		Example: `  linear milestone create -p "API v2" --name Beta --target 2027-02-01`,
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := resolveProject(cproject)
			if err != nil {
				return err
			}
			input := map[string]any{"projectId": p.ID, "name": name}
			if desc != "" {
				input["description"] = desc
			}
			if target != "" {
				input["targetDate"] = target
			}
			m, err := lc.CreateMilestone(input)
			if err != nil {
				return err
			}
			remember("milestone:"+p.ID, m.Name, m.ID, "")
			info("Created milestone %s in %s", m.Name, p.Name)
			return renderOne(m, milestoneTable)
		},
	})
	create.Flags().StringVarP(&cproject, "project", "p", "", "Project name, id or URL (required)")
	create.Flags().StringVar(&name, "name", "", "Name (required)")
	create.Flags().StringVar(&desc, "description", "", "Description (Markdown)")
	create.Flags().StringVar(&target, "target", "", "Target date YYYY-MM-DD")
	_ = create.MarkFlagRequired("project")
	_ = create.MarkFlagRequired("name")
	cmd.AddCommand(create)

	var uname, udesc, utarget string
	upd := mutating(&cobra.Command{
		Use: "update <milestone-id>", Short: "Change a milestone", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			input := map[string]any{}
			if changed(cmd, "name") {
				input["name"] = uname
			}
			if changed(cmd, "description") {
				input["description"] = udesc
			}
			if changed(cmd, "target") {
				input["targetDate"] = nilIfEmpty(map[bool]string{true: "", false: utarget}[isNone(utarget)])
			}
			if len(input) == 0 {
				return fmt.Errorf("pass --name, --description or --target")
			}
			m, err := lc.UpdateMilestone(args[0], input)
			if err != nil {
				return err
			}
			info("Updated milestone %s", m.Name)
			return renderOne(m, milestoneTable)
		},
	})
	upd.Flags().StringVar(&uname, "name", "", "New name")
	upd.Flags().StringVar(&udesc, "description", "", "New description")
	upd.Flags().StringVar(&utarget, "target", "", "New target date YYYY-MM-DD (none to clear)")
	cmd.AddCommand(upd)
	cmd.AddCommand(deleteCmd("milestone", "Delete a milestone", func(id string) error { return lc.DeleteMilestone(id) }))
	return cmd
}

func newProjectUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "project-update", Aliases: []string{"project-updates", "pu"}, Short: "Read and post project status updates"}
	var (
		limit int
		all   bool
	)
	list := &cobra.Command{
		Use: "list <project>", Aliases: []string{"ls"}, Short: "List a project's status updates, newest first", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectID, err := projectIDFor(args[0])
			if err != nil {
				return err
			}
			us, err := lc.ProjectUpdates(projectID, effectiveLimit(limit, all))
			if err != nil {
				return err
			}
			return render(us, &output.TableDef{
				Headers: []string{"DATE", "HEALTH", "AUTHOR", "BODY", "ID"},
				RowFunc: func(item any) []string {
					u := item.(client.ProjectUpdate)
					return []string{shortDate(u.CreatedAt), u.Health, userName(u.User), truncate(u.Body, 70), u.ID}
				},
			})
		},
	}
	addListFlags(list, &limit, &all, 10)
	cmd.AddCommand(list)
	var body, bodyFile, health string
	create := mutating(&cobra.Command{
		Use: "create <project>", Short: "Post a status update on a project", Args: cobra.ExactArgs(1),
		Example: `  linear project-update create "API v2" --health atRisk -b "Blocked on auth review"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := resolveProject(args[0])
			if err != nil {
				return err
			}
			text, ok, err := readText(body, bodyFile)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("pass the update with -b or -F")
			}
			input := map[string]any{"projectId": p.ID, "body": text}
			if health != "" {
				h := map[string]string{"ontrack": "onTrack", "on-track": "onTrack", "atrisk": "atRisk", "at-risk": "atRisk", "offtrack": "offTrack", "off-track": "offTrack"}[strings.ToLower(health)]
				if h == "" {
					return fmt.Errorf("--health must be onTrack, atRisk or offTrack")
				}
				input["health"] = h
			}
			u, err := lc.CreateProjectUpdate(input)
			if err != nil {
				return err
			}
			info("Posted update on %s: %s", p.Name, u.URL)
			return render(u, nil)
		},
	})
	create.Flags().StringVarP(&body, "body", "b", "", "Update text in Markdown (\"-\" reads stdin)")
	create.Flags().StringVarP(&bodyFile, "body-file", "F", "", "Read the update from a file")
	create.Flags().StringVar(&health, "health", "", "onTrack, atRisk or offTrack")
	cmd.AddCommand(create)
	return cmd
}

var documentTable = &output.TableDef{
	Headers: []string{"TITLE", "PARENT", "UPDATED", "ID"},
	RowFunc: func(item any) []string {
		d := item.(client.Document)
		parent := "-"
		switch {
		case d.Project != nil:
			parent = "project: " + d.Project.Name
		case d.Issue != nil:
			parent = "issue: " + d.Issue.Identifier
		case d.Team != nil:
			parent = "team: " + d.Team.Key
		}
		return []string{truncate(d.Title, 50), truncate(parent, 30), shortDate(d.UpdatedAt), d.ID}
	},
}

func newDocumentCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "document", Aliases: []string{"documents", "doc", "docs"}, Short: "Manage documents"}
	var (
		limit          int
		all            bool
		project, query string
	)
	list := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List documents (filter by --project or --query)", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			filter := map[string]any{}
			if project != "" {
				p, err := resolveProject(project)
				if err != nil {
					return err
				}
				filter["project"] = map[string]any{"id": map[string]any{"eq": p.ID}}
			}
			if query != "" {
				filter["title"] = map[string]any{"containsIgnoreCase": query}
			}
			ds, err := lc.Documents(filter, false, effectiveLimit(limit, all))
			if err != nil {
				return err
			}
			return render(ds, documentTable)
		},
	}
	addListFlags(list, &limit, &all, 50)
	list.Flags().StringVarP(&project, "project", "p", "", "Only documents in this project")
	list.Flags().StringVar(&query, "query", "", "Title contains")
	cmd.AddCommand(list)
	cmd.AddCommand(&cobra.Command{
		Use: "get <document-id>", Aliases: []string{"view"}, Short: "Show a document (prints Markdown)", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := lc.Document(docRef(args[0]))
			if err != nil {
				return err
			}
			if machineOutput() {
				return render(d, nil)
			}
			fmt.Printf("# %s\n\n", d.Title)
			if d.Content != nil {
				fmt.Println(strings.TrimSpace(*d.Content))
			}
			return nil
		},
	})
	cmd.AddCommand(newDocumentWriteCmd(false), newDocumentWriteCmd(true))
	cmd.AddCommand(deleteCmd("document", "Move a document to the trash", func(id string) error { return lc.DeleteDocument(docRef(id)) }))
	return cmd
}

// docRef accepts a document id, slug id, or URL (…/document/title-<slugId>).
func docRef(ref string) string {
	if i := strings.Index(ref, "/document/"); i >= 0 {
		tail := strings.Trim(ref[i+len("/document/"):], "/")
		if j := strings.LastIndex(tail, "-"); j >= 0 {
			return tail[j+1:]
		}
		return tail
	}
	return ref
}

func newDocumentWriteCmd(update bool) *cobra.Command {
	var title, content, contentFile, project, issue, icon string
	use, short, args := "create", "Create a document (in a project, an issue, or the default team)", cobra.NoArgs
	if update {
		use, short, args = "update <document-id>", "Change a document's title or content", cobra.ExactArgs(1)
	}
	c := mutating(&cobra.Command{
		Use: use, Short: short, Args: args,
		RunE: func(cmd *cobra.Command, a []string) error {
			input := map[string]any{}
			if changed(cmd, "title") {
				input["title"] = title
			}
			if changed(cmd, "content", "content-file") {
				text, _, err := readText(content, contentFile)
				if err != nil {
					return err
				}
				input["content"] = text
			}
			if changed(cmd, "icon") {
				input["icon"] = icon
			}
			if project != "" {
				p, err := resolveProject(project)
				if err != nil {
					return err
				}
				input["projectId"] = p.ID
			}
			if issue != "" {
				id, err := issueRef([]string{issue})
				if err != nil {
					return err
				}
				input["issueId"] = id
			}
			var d *client.Document
			var err error
			if update {
				if len(input) == 0 {
					return fmt.Errorf("nothing to change")
				}
				d, err = lc.UpdateDocument(docRef(a[0]), input)
			} else {
				if title == "" {
					return fmt.Errorf("--title is required")
				}
				if project == "" && issue == "" {
					t, terr := resolveTeam("")
					if terr != nil {
						return fmt.Errorf("a document needs a --project, --issue or team: %w", terr)
					}
					input["teamId"] = t.ID
				}
				d, err = lc.CreateDocument(input)
			}
			if err != nil {
				return err
			}
			info("%s document %s %s", map[bool]string{false: "Created", true: "Updated"}[update], d.Title, d.URL)
			if machineOutput() {
				return render(d, nil)
			}
			return renderOne(d, documentTable)
		},
	})
	c.Flags().StringVar(&title, "title", "", "Title")
	c.Flags().StringVar(&content, "content", "", "Content in Markdown (\"-\" reads stdin)")
	c.Flags().StringVarP(&contentFile, "content-file", "F", "", "Read the content from a file")
	c.Flags().StringVar(&icon, "icon", "", "Icon")
	c.Flags().StringVarP(&project, "project", "p", "", "Project to put the document in (moves it on update)")
	c.Flags().StringVar(&issue, "issue", "", "Issue to put the document in (moves it on update)")
	return c
}

func newInitiativeCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "initiative", Aliases: []string{"initiatives"}, Short: "List and view initiatives"}
	var (
		limit    int
		all      bool
		archived bool
	)
	table := &output.TableDef{
		Headers: []string{"NAME", "STATUS", "HEALTH", "OWNER", "TARGET", "ID"},
		RowFunc: func(item any) []string {
			i := item.(client.Initiative)
			return []string{truncate(i.Name, 40), i.Status, dash(i.Health), userName(i.Owner), dash(i.TargetDate), i.ID}
		},
	}
	list := &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List initiatives", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			is, err := lc.Initiatives(nil, archived, effectiveLimit(limit, all))
			if err != nil {
				return err
			}
			return render(is, table)
		},
	}
	addListFlags(list, &limit, &all, 50)
	list.Flags().BoolVar(&archived, "include-archived", false, "Include archived initiatives")
	cmd.AddCommand(list)
	cmd.AddCommand(&cobra.Command{
		Use: "get <initiative-id>", Aliases: []string{"view"}, Short: "Show an initiative and its projects", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			i, err := lc.Initiative(args[0])
			if err != nil {
				return err
			}
			if machineOutput() {
				return render(i, nil)
			}
			w := os.Stdout
			fmt.Fprintf(w, "%s\n\n", i.Name)
			kv(w, "Status", i.Status)
			kv(w, "Health", i.Health)
			kv(w, "Owner", userName(i.Owner))
			kv(w, "Target", i.TargetDate)
			kv(w, "URL", i.URL)
			if i.Description != "" {
				fmt.Fprintf(w, "\n%s\n", i.Description)
			}
			if len(i.Projects) > 0 {
				fmt.Fprintf(w, "\nProjects:\n")
				for _, p := range i.Projects {
					fmt.Fprintf(w, "  %s\n", p.Name)
				}
			}
			return nil
		},
	})
	return cmd
}

func newViewCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "view", Aliases: []string{"views"}, Short: "List custom views and their issues"}
	var limit int
	var all bool
	cmd.AddCommand(&cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List custom views", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			vs, err := lc.CustomViews(0)
			if err != nil {
				return err
			}
			return render(vs, &output.TableDef{
				Headers: []string{"NAME", "TYPE", "SHARED", "TEAM", "OWNER", "ID"},
				RowFunc: func(item any) []string {
					v := item.(client.CustomView)
					team := "-"
					if v.Team != nil {
						team = v.Team.Key
					}
					return []string{truncate(v.Name, 40), dash(v.ModelName), fmt.Sprint(v.Shared), team, userName(v.Owner), v.ID}
				},
			})
		},
	})
	issues := &cobra.Command{
		Use: "issues <view-id>", Short: "List the issues a custom view shows", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			is, err := lc.CustomViewIssues(args[0], effectiveLimit(limit, all))
			if err != nil {
				return err
			}
			return render(is, issueTable)
		},
	}
	addListFlags(issues, &limit, &all, 100)
	cmd.AddCommand(issues)
	return cmd
}
