package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/piyush-gambhir/linear-cli/cli-go/internal/client"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/output"
)

func newIssueCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "issue",
		Aliases: []string{"issues", "i"},
		Short:   "List, view, create and change issues",
		Long: `Work with Linear issues.

An issue argument can be an identifier (ENG-123), a Linear issue URL, a bare
number in the default team (123), or an id. Leave it out (or pass @git) to use
the issue named in the current git branch, e.g. "eng-123-fix-login".

Examples:
  linear issue mine
  linear issue list --team ENG --state "In Progress" --assignee @me
  linear issue search "login timeout"
  linear issue get ENG-123
  linear issue create -t "Fix login" -d "Steps..." --priority high --label bug
  linear issue update ENG-123 --state "In Review" --add-label needs-qa
  linear issue start                 # git branch's issue -> first "started" state
  linear issue comment ENG-123 -b "Shipped in #42"`,
	}
	cmd.AddCommand(
		newIssueListCmd(false), newIssueListCmd(true), newIssueSearchCmd(), newIssueGetCmd(),
		newIssuePrintCmd("branch", "Print the git branch name Linear suggests for an issue", func(i *client.Issue) string { return i.BranchName }),
		newIssuePrintCmd("url", "Print an issue's URL", func(i *client.Issue) string { return i.URL }),
		newIssueCreateCmd(), newIssueUpdateCmd(),
		newIssueMoveCmd(), newIssueStateShortcut("start", "started", "Move an issue to its team's first started state"),
		newIssueStateShortcut("done", "completed", "Move an issue to its team's completed state"),
		newIssueStateShortcut("cancel", "canceled", "Move an issue to its team's canceled state"),
		newIssueStateShortcut("backlog", "backlog", "Move an issue to its team's backlog state"),
		newIssueAssignCmd(), newIssueDeleteCmd(), newIssueArchiveCmd(true), newIssueArchiveCmd(false),
		newIssueCommentCmd(), newIssueCommentsCmd(),
		newIssueSubscribeCmd(true), newIssueSubscribeCmd(false),
		newIssueRelateCmd(), newIssueRelationsCmd(), newIssueUnrelateCmd(),
		newIssueAttachCmd(), newIssueLinkCmd(), newIssueAttachmentsCmd(), newIssueDetachCmd(),
	)
	return cmd
}

var issueTable = &output.TableDef{
	Headers: []string{"ID", "STATE", "PRIORITY", "ASSIGNEE", "TITLE", "UPDATED"},
	RowFunc: func(item any) []string {
		i := item.(client.Issue)
		state := "-"
		if i.State != nil {
			state = i.State.Name
		}
		return []string{i.Identifier, state, dash(i.PriorityLabel), userName(i.Assignee), truncate(i.Title, 70), shortDate(i.UpdatedAt)}
	},
}

// issueArgs splits args into the issue reference and the rest, where the
// issue may be left out (then it comes from the git branch).
func issueArgs(args []string, rest int) (string, []string, error) {
	if len(args) > rest {
		id, err := issueRef(args[:1])
		return id, args[1:], err
	}
	id, err := issueRef(nil)
	return id, args, err
}

func sinceTime(s string) (string, error) {
	s = strings.TrimSpace(s)
	if m := regexp.MustCompile(`^(\d+)([hdwm])$`).FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1])
		unit := map[string]time.Duration{"h": time.Hour, "d": 24 * time.Hour, "w": 7 * 24 * time.Hour, "m": 30 * 24 * time.Hour}[m[2]]
		return time.Now().Add(-time.Duration(n) * unit).UTC().Format(time.RFC3339), nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC().Format(time.RFC3339), nil
		}
	}
	return "", fmt.Errorf("invalid time %q (use 24h, 7d, 2w, 3m or YYYY-MM-DD)", s)
}

type issueFilterFlags struct {
	assignee, project, cycle, priority, parent, creator string
	updatedSince, createdSince, filterJSON              string
	states, labels                                      []string
	mine, includeDone, allTeams                         bool
}

func (f *issueFilterFlags) register(c *cobra.Command, withTeamScope bool) {
	fl := c.Flags()
	fl.StringVarP(&f.assignee, "assignee", "a", "", "Assignee: @me, email, name, or none")
	fl.BoolVar(&f.mine, "mine", false, "Only issues assigned to you (same as --assignee @me)")
	fl.StringArrayVarP(&f.states, "state", "s", nil, "State name or type (triage, backlog, unstarted, started, completed, canceled); repeatable")
	fl.StringArrayVarP(&f.labels, "label", "l", nil, "Label name; repeatable (issues must have every label)")
	fl.StringVarP(&f.project, "project", "p", "", "Project name, id, slug or URL")
	fl.StringVar(&f.cycle, "cycle", "", "Cycle: current, next, previous, a number, or id (needs a team)")
	fl.StringVar(&f.priority, "priority", "", "Priority: urgent, high, medium, low, none")
	fl.StringVar(&f.parent, "parent", "", "Only sub-issues of this issue")
	fl.StringVar(&f.creator, "creator", "", "Creator: @me, email or name")
	fl.StringVar(&f.updatedSince, "updated-since", "", "Updated since (24h, 7d, 2w, YYYY-MM-DD)")
	fl.StringVar(&f.createdSince, "created-since", "", "Created since (24h, 7d, 2w, YYYY-MM-DD)")
	fl.BoolVar(&f.includeDone, "include-done", false, "Include completed and canceled issues (excluded by default unless --state is given)")
	fl.StringVar(&f.filterJSON, "filter", "", "Raw IssueFilter JSON merged into the filter (see Linear's GraphQL schema)")
	if withTeamScope {
		fl.BoolVar(&f.allTeams, "all-teams", false, "Ignore the default team and list across all teams")
	}
}

func (f *issueFilterFlags) build(cmd *cobra.Command, scopeTeam bool) (map[string]any, *client.Team, error) {
	filter := map[string]any{}
	var and []any
	var team *client.Team
	if scopeTeam && !f.allTeams && (cmd.Flags().Changed("team") || defaultTeamRef() != "") || f.cycle != "" {
		t, err := resolveTeam("")
		if err != nil {
			return nil, nil, err
		}
		team = t
		filter["team"] = map[string]any{"id": map[string]any{"eq": t.ID}}
	}
	if f.mine {
		f.assignee = "@me"
	}
	if f.assignee != "" {
		switch strings.ToLower(f.assignee) {
		case "@me", "me":
			filter["assignee"] = map[string]any{"isMe": map[string]any{"eq": true}}
		case "none", "unassigned":
			filter["assignee"] = map[string]any{"null": true}
		default:
			id, err := resolveUser(f.assignee)
			if err != nil {
				return nil, nil, err
			}
			filter["assignee"] = map[string]any{"id": map[string]any{"eq": id}}
		}
	}
	if f.creator != "" {
		if strings.EqualFold(f.creator, "@me") || strings.EqualFold(f.creator, "me") {
			filter["creator"] = map[string]any{"isMe": map[string]any{"eq": true}}
		} else {
			id, err := resolveUser(f.creator)
			if err != nil {
				return nil, nil, err
			}
			filter["creator"] = map[string]any{"id": map[string]any{"eq": id}}
		}
	}
	if len(f.states) > 0 {
		var names, types []string
		for _, s := range f.states {
			for _, part := range strings.Split(s, ",") {
				part = strings.TrimSpace(part)
				if stateTypes[strings.ToLower(part)] {
					types = append(types, strings.ToLower(part))
				} else if part != "" {
					names = append(names, part)
				}
			}
		}
		var ors []any
		for _, n := range names {
			ors = append(ors, map[string]any{"name": map[string]any{"eqIgnoreCase": n}})
		}
		if len(types) > 0 {
			ors = append(ors, map[string]any{"type": map[string]any{"in": types}})
		}
		filter["state"] = map[string]any{"or": ors}
	} else if !f.includeDone {
		filter["state"] = map[string]any{"type": map[string]any{"nin": []string{"completed", "canceled"}}}
	}
	for _, l := range f.labels {
		for _, part := range strings.Split(l, ",") {
			if part = strings.TrimSpace(part); part != "" {
				and = append(and, map[string]any{"labels": map[string]any{"some": map[string]any{"name": map[string]any{"eqIgnoreCase": part}}}})
			}
		}
	}
	if f.project != "" {
		if isNone(f.project) {
			filter["project"] = map[string]any{"null": true}
		} else {
			p, err := resolveProject(f.project)
			if err != nil {
				return nil, nil, err
			}
			filter["project"] = map[string]any{"id": map[string]any{"eq": p.ID}}
		}
	}
	if f.cycle != "" {
		cy, err := resolveCycle(team.ID, f.cycle)
		if err != nil {
			return nil, nil, err
		}
		filter["cycle"] = map[string]any{"id": map[string]any{"eq": cy.ID}}
	}
	if f.priority != "" {
		p, err := parsePriority(f.priority)
		if err != nil {
			return nil, nil, err
		}
		filter["priority"] = map[string]any{"eq": p}
	}
	if f.parent != "" {
		ref, err := issueRef([]string{f.parent})
		if err != nil {
			return nil, nil, err
		}
		parent, err := lc.Issue(ref)
		if err != nil {
			return nil, nil, err
		}
		filter["parent"] = map[string]any{"id": map[string]any{"eq": parent.ID}}
	}
	for flag, field := range map[string]string{f.updatedSince: "updatedAt", f.createdSince: "createdAt"} {
		if flag == "" {
			continue
		}
		ts, err := sinceTime(flag)
		if err != nil {
			return nil, nil, err
		}
		filter[field] = map[string]any{"gte": ts}
	}
	if f.filterJSON != "" {
		var extra map[string]any
		if err := json.Unmarshal([]byte(f.filterJSON), &extra); err != nil {
			return nil, nil, fmt.Errorf("--filter is not a JSON object: %w", err)
		}
		for k, v := range extra {
			filter[k] = v
		}
	}
	if len(and) > 0 {
		filter["and"] = and
	}
	return filter, team, nil
}

func newIssueListCmd(mine bool) *cobra.Command {
	var (
		f               issueFilterFlags
		limit           int
		all             bool
		orderBy         string
		includeArchived bool
	)
	use, short := "list", "List issues (open issues in the default team unless filtered)"
	aliases := []string{"ls"}
	if mine {
		use, short, aliases = "mine", "List open issues assigned to you, across all teams", nil
	}
	c := &cobra.Command{
		Use:     use,
		Aliases: aliases,
		Short:   short,
		Long: short + `.

Completed and canceled issues are left out unless you pass --state or
--include-done. With a default team (--team, LINEAR_TEAM, or 'linear config
set team'), list shows that team; --all-teams lists every team.

Examples:
  linear issue list --team ENG
  linear issue list --assignee @me --state started -o json
  linear issue list --label bug --label regression --priority urgent
  linear issue list --project "Mobile launch" --include-done --all
  linear issue list --cycle current --team ENG
  linear issue list --updated-since 7d --order-by updated`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if mine {
				f.mine = true
			}
			filter, _, err := f.build(cmd, !mine)
			if err != nil {
				return err
			}
			ob := map[string]string{"": "", "created": "createdAt", "updated": "updatedAt", "createdAt": "createdAt", "updatedAt": "updatedAt"}[orderBy]
			if ob == "" && orderBy != "" {
				return fmt.Errorf("--order-by must be created or updated")
			}
			if ob == "" {
				ob = "updatedAt"
			}
			issues, err := lc.Issues(client.IssueListOptions{Filter: filter, OrderBy: ob, IncludeArchived: includeArchived, Limit: effectiveLimit(limit, all)})
			if err != nil {
				return err
			}
			if len(issues) == 0 {
				info("No issues match.")
			}
			return render(issues, issueTable)
		},
	}
	f.register(c, !mine)
	addListFlags(c, &limit, &all, 50)
	c.Flags().StringVar(&orderBy, "order-by", "updated", "Sort by: updated or created (newest first)")
	c.Flags().BoolVar(&includeArchived, "include-archived", false, "Include archived issues")
	return c
}

func newIssueSearchCmd() *cobra.Command {
	var (
		limit                   int
		all, comments, archived bool
		f                       issueFilterFlags
	)
	c := &cobra.Command{
		Use:   "search <text>",
		Short: "Full-text search for issues",
		Long: `Search issues by text (title, description, and optionally comments).
Searches every team unless --team is given. Filters from 'issue list' narrow
the results; unlike list, done issues are included unless you pass --state.

Examples:
  linear issue search "login timeout"
  linear issue search "oauth" --team ENG --include-comments -o json`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("include-done") {
				f.includeDone = true
			}
			filter, _, err := f.build(cmd, false)
			if err != nil {
				return err
			}
			opts := client.IssueSearchOptions{Term: strings.Join(args, " "), Filter: filter, IncludeComments: comments, IncludeArchived: archived, Limit: effectiveLimit(limit, all)}
			if cmd.Flags().Changed("team") {
				t, err := resolveTeam("")
				if err != nil {
					return err
				}
				opts.TeamID = t.ID
			}
			issues, err := lc.SearchIssues(opts)
			if err != nil {
				return err
			}
			if len(issues) == 0 {
				info("No issues match.")
			}
			return render(issues, issueTable)
		},
	}
	f.register(c, false)
	addListFlags(c, &limit, &all, 25)
	c.Flags().BoolVar(&comments, "include-comments", false, "Also match comment text")
	c.Flags().BoolVar(&archived, "include-archived", false, "Include archived issues")
	return c
}

func newIssueGetCmd() *cobra.Command {
	var comments int
	c := &cobra.Command{
		Use:     "get [issue]",
		Aliases: []string{"view", "show"},
		Short:   "Show an issue with its description, sub-issues, relations and attachments",
		Long: `Show an issue. Without an argument, shows the issue named in the current git
branch. -o json returns the full issue (description, children, relations,
inverseRelations, attachments, subscribers; with --comments, comments too).

Examples:
  linear issue get ENG-123
  linear issue get                     # issue from the git branch
  linear issue get ENG-123 --comments 10 -o json`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := issueRef(args)
			if err != nil {
				return err
			}
			issue, err := lc.Issue(id)
			if err != nil {
				return err
			}
			if comments > 0 {
				cs, err := lc.IssueComments(issue.ID, comments)
				if err != nil {
					return err
				}
				for _, cm := range cs {
					issue.Comments = append(issue.Comments, client.CommentLite{ID: cm.ID, Body: cm.Body, CreatedAt: cm.CreatedAt, User: cm.User})
				}
			}
			if machineOutput() {
				return render(issue, nil)
			}
			printIssue(os.Stdout, issue)
			return nil
		},
	}
	c.Flags().IntVarP(&comments, "comments", "c", 0, "Also show the first N comments")
	return c
}

func printIssue(w io.Writer, i *client.Issue) {
	fmt.Fprintf(w, "%s  %s\n\n", i.Identifier, i.Title)
	if i.State != nil {
		kv(w, "State", fmt.Sprintf("%s (%s)", i.State.Name, i.State.Type))
	}
	kv(w, "Priority", i.PriorityLabel)
	if i.Team != nil {
		kv(w, "Team", fmt.Sprintf("%s (%s)", i.Team.Name, i.Team.Key))
	}
	if i.Assignee != nil {
		kv(w, "Assignee", userName(i.Assignee))
	}
	if i.Creator != nil {
		kv(w, "Creator", userName(i.Creator))
	}
	if i.Project != nil {
		kv(w, "Project", i.Project.Name)
	}
	if i.ProjectMilestone != nil {
		kv(w, "Milestone", i.ProjectMilestone.Name)
	}
	if i.Cycle != nil {
		kv(w, "Cycle", strings.TrimSpace(fmt.Sprintf("%d %s", int(i.Cycle.Number), i.Cycle.Name)))
	}
	if i.Estimate != nil {
		kv(w, "Estimate", strconv.FormatFloat(*i.Estimate, 'f', -1, 64))
	}
	kv(w, "Due", i.DueDate)
	if len(i.Labels) > 0 {
		names := make([]string, 0, len(i.Labels))
		for _, l := range i.Labels {
			names = append(names, l.Name)
		}
		kv(w, "Labels", strings.Join(names, ", "))
	}
	if i.Parent != nil {
		kv(w, "Parent", i.Parent.Identifier+" "+i.Parent.Title)
	}
	kv(w, "Created", shortDate(i.CreatedAt))
	kv(w, "Updated", shortDate(i.UpdatedAt))
	if i.ArchivedAt != "" {
		kv(w, "Archived", shortDate(i.ArchivedAt))
	}
	kv(w, "URL", i.URL)
	kv(w, "Branch", i.BranchName)
	if i.Description != nil && strings.TrimSpace(*i.Description) != "" {
		fmt.Fprintf(w, "\n%s\n", strings.TrimSpace(*i.Description))
	}
	if len(i.Children) > 0 {
		fmt.Fprintf(w, "\nSub-issues:\n")
		for _, ch := range i.Children {
			st := ""
			if ch.State != nil {
				st = "[" + ch.State.Name + "] "
			}
			fmt.Fprintf(w, "  %s %s%s\n", ch.Identifier, st, ch.Title)
		}
	}
	if len(i.Relations)+len(i.InverseRelations) > 0 {
		fmt.Fprintf(w, "\nRelations:\n")
		for _, r := range i.Relations {
			if r.RelatedIssue != nil {
				fmt.Fprintf(w, "  %-14s %s %s\n", relationLabel(r.Type, false), r.RelatedIssue.Identifier, r.RelatedIssue.Title)
			}
		}
		for _, r := range i.InverseRelations {
			if r.Issue != nil {
				fmt.Fprintf(w, "  %-14s %s %s\n", relationLabel(r.Type, true), r.Issue.Identifier, r.Issue.Title)
			}
		}
	}
	if len(i.Attachments) > 0 {
		fmt.Fprintf(w, "\nAttachments:\n")
		for _, a := range i.Attachments {
			fmt.Fprintf(w, "  %s  %s\n", a.Title, a.URL)
		}
	}
	if len(i.Comments) > 0 {
		fmt.Fprintf(w, "\nComments:\n")
		for _, cm := range i.Comments {
			fmt.Fprintf(w, "\n  %s, %s:\n", userName(cm.User), shortDate(cm.CreatedAt))
			for _, line := range strings.Split(strings.TrimSpace(cm.Body), "\n") {
				fmt.Fprintf(w, "    %s\n", line)
			}
		}
	}
}

func relationLabel(t string, inverse bool) string {
	switch t {
	case "blocks":
		if inverse {
			return "blocked by"
		}
		return "blocks"
	case "duplicate":
		if inverse {
			return "duplicated by"
		}
		return "duplicate of"
	case "similar":
		return "similar to"
	default:
		return "related to"
	}
}

func newIssuePrintCmd(use, short string, pick func(*client.Issue) string) *cobra.Command {
	return &cobra.Command{
		Use:   use + " [issue]",
		Short: short,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := issueRef(args)
			if err != nil {
				return err
			}
			issue, err := lc.Issue(id)
			if err != nil {
				return err
			}
			if machineOutput() {
				return render(map[string]string{"identifier": issue.Identifier, use: pick(issue)}, nil)
			}
			fmt.Println(pick(issue))
			return nil
		},
	}
}

// issueFields holds flags shared by create and update.
type issueFields struct {
	title, description, descFile, assignee, state, priority string
	project, milestone, cycle, parent, due                  string
	estimate                                                float64
	labels, addLabels, removeLabels                         []string
}

// apply resolves the flags that were set into an IssueCreateInput/IssueUpdateInput.
func (f *issueFields) apply(cmd *cobra.Command, input map[string]any, teamID string, projectID string) error {
	if changed(cmd, "title") {
		input["title"] = f.title
	}
	if changed(cmd, "description", "description-file") {
		text, _, err := readText(f.description, f.descFile)
		if err != nil {
			return err
		}
		input["description"] = text
	}
	if changed(cmd, "assignee") {
		id, err := resolveUser(f.assignee)
		if err != nil {
			return err
		}
		input["assigneeId"] = nilIfEmpty(id)
	}
	if changed(cmd, "state") {
		st, err := resolveState(teamID, f.state)
		if err != nil {
			return err
		}
		input["stateId"] = st.ID
	}
	if changed(cmd, "priority") {
		p, err := parsePriority(f.priority)
		if err != nil {
			return err
		}
		input["priority"] = p
	}
	if changed(cmd, "estimate") {
		input["estimate"] = int(f.estimate)
	}
	if changed(cmd, "due") {
		if isNone(f.due) {
			input["dueDate"] = nil
		} else {
			if _, err := time.Parse("2006-01-02", f.due); err != nil {
				return fmt.Errorf("--due must be YYYY-MM-DD or none")
			}
			input["dueDate"] = f.due
		}
	}
	if changed(cmd, "project") {
		if isNone(f.project) {
			input["projectId"] = nil
			projectID = ""
		} else {
			p, err := resolveProject(f.project)
			if err != nil {
				return err
			}
			input["projectId"] = p.ID
			projectID = p.ID
		}
	}
	if changed(cmd, "milestone") {
		if isNone(f.milestone) {
			input["projectMilestoneId"] = nil
		} else {
			if projectID == "" {
				return fmt.Errorf("--milestone needs a project: pass --project (or set one on the issue first)")
			}
			id, err := resolveMilestone(projectID, f.milestone)
			if err != nil {
				return err
			}
			input["projectMilestoneId"] = id
		}
	}
	if changed(cmd, "cycle") {
		if isNone(f.cycle) {
			input["cycleId"] = nil
		} else {
			cy, err := resolveCycle(teamID, f.cycle)
			if err != nil {
				return err
			}
			input["cycleId"] = cy.ID
		}
	}
	if changed(cmd, "parent") {
		if isNone(f.parent) {
			input["parentId"] = nil
		} else {
			ref, err := issueRef([]string{f.parent})
			if err != nil {
				return err
			}
			parent, err := lc.Issue(ref)
			if err != nil {
				return err
			}
			input["parentId"] = parent.ID
		}
	}
	var labelKeys []string
	var labelGroups [][]string
	if changed(cmd, "label") {
		labelKeys = append(labelKeys, "labelIds")
		labelGroups = append(labelGroups, f.labels)
	}
	if changed(cmd, "add-label") {
		labelKeys = append(labelKeys, "addedLabelIds")
		labelGroups = append(labelGroups, f.addLabels)
	}
	if changed(cmd, "remove-label") {
		labelKeys = append(labelKeys, "removedLabelIds")
		labelGroups = append(labelGroups, f.removeLabels)
	}
	if len(labelGroups) > 0 {
		resolved, err := resolveLabelGroups(teamID, labelGroups...)
		if err != nil {
			return err
		}
		for i, key := range labelKeys {
			input[key] = resolved[i]
		}
	}
	return nil
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (f *issueFields) register(c *cobra.Command, update bool) {
	fl := c.Flags()
	fl.StringVarP(&f.title, "title", "t", "", "Title")
	fl.StringVarP(&f.description, "description", "d", "", "Description in Markdown (\"-\" reads stdin)")
	fl.StringVarP(&f.descFile, "description-file", "F", "", "Read the description from a file (\"-\" for stdin)")
	fl.StringVarP(&f.assignee, "assignee", "a", "", "Assignee: @me, email, name (none to unassign)")
	fl.StringVarP(&f.state, "state", "s", "", "Workflow state name or type (e.g. \"In Progress\", started)")
	fl.StringVar(&f.priority, "priority", "", "Priority: urgent, high, medium, low, none (or 0-4)")
	fl.StringVarP(&f.project, "project", "p", "", "Project name, id or URL (none to remove)")
	fl.StringVar(&f.milestone, "milestone", "", "Project milestone name (none to remove)")
	fl.StringVar(&f.cycle, "cycle", "", "Cycle: current, next, a number (none to remove)")
	fl.StringVar(&f.parent, "parent", "", "Parent issue, making this a sub-issue (none to detach)")
	fl.StringVar(&f.due, "due", "", "Due date YYYY-MM-DD (none to clear)")
	fl.Float64Var(&f.estimate, "estimate", 0, "Estimate points")
	if update {
		fl.StringArrayVarP(&f.labels, "label", "l", nil, "Replace all labels with these (repeatable)")
		fl.StringArrayVar(&f.addLabels, "add-label", nil, "Add a label (repeatable)")
		fl.StringArrayVar(&f.removeLabels, "remove-label", nil, "Remove a label (repeatable)")
	} else {
		fl.StringArrayVarP(&f.labels, "label", "l", nil, "Label name (repeatable)")
	}
}

func newIssueCreateCmd() *cobra.Command {
	var (
		f              issueFields
		allowDuplicate bool
	)
	c := &cobra.Command{
		Use:   "create",
		Short: "Create an issue",
		Long: `Create an issue in the default team (or --team). Names are resolved for you:
states, labels and cycles within the team, users by email or name, projects by
name. The description is Markdown.

Rerunning the same create is safe: if you created an issue with the same title
in the same team in the last 10 minutes, that issue is returned instead of a
second one. Pass --allow-duplicate to create it anyway.

Examples:
  linear issue create -t "Fix login" --team ENG
  linear issue create -t "Crash on save" -d "Steps:\n1. ..." --priority urgent --label bug -a @me
  git log -1 --format=%B | linear issue create -t "Follow-up" -F -
  linear issue create -t "Subtask" --parent ENG-120 --state started --cycle current`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if f.title == "" {
				if !canPrompt() {
					return fmt.Errorf("--title is required")
				}
				t, err := prompt("Title: ")
				if err != nil {
					return err
				}
				if f.title = t; t == "" {
					return fmt.Errorf("a title is required")
				}
				_ = cmd.Flags().Set("title", t)
			}
			team, err := resolveTeam("")
			if err != nil {
				return err
			}
			input := map[string]any{"teamId": team.ID}
			if err := f.apply(cmd, input, team.ID, ""); err != nil {
				return err
			}
			if !allowDuplicate {
				if dup := recentDuplicate(team.ID, f.title); dup != nil {
					info("Returning %s: you created an issue with this title in %s in the last 10 minutes (pass --allow-duplicate to create another)", dup.Identifier, team.Key)
					return renderIssueResult(dup)
				}
			}
			issue, err := lc.CreateIssue(input)
			if err != nil {
				return err
			}
			info("Created %s %s", issue.Identifier, issue.URL)
			return renderIssueResult(issue)
		},
	}
	f.register(c, false)
	c.Flags().BoolVar(&allowDuplicate, "allow-duplicate", false, "Create even if you just created an issue with the same title")
	return mutating(c)
}

func recentDuplicate(teamID, title string) *client.Issue {
	since := time.Now().Add(-10 * time.Minute).UTC().Format(time.RFC3339)
	issues, err := lc.Issues(client.IssueListOptions{Limit: 1, Filter: map[string]any{
		"team":      map[string]any{"id": map[string]any{"eq": teamID}},
		"title":     map[string]any{"eq": title},
		"creator":   map[string]any{"isMe": map[string]any{"eq": true}},
		"createdAt": map[string]any{"gte": since},
	}})
	if err != nil || len(issues) == 0 {
		return nil
	}
	return &issues[0]
}

func renderIssueResult(issue *client.Issue) error {
	if machineOutput() {
		return render(issue, nil)
	}
	return renderOne(issue, issueTable)
}

func hasNonUUIDToken(values []string) bool {
	for _, n := range values {
		for _, part := range strings.Split(n, ",") {
			if part = strings.TrimSpace(part); part != "" && !isUUID(part) {
				return true
			}
		}
	}
	return false
}

func (f *issueFields) needsCurrentTeam(cmd *cobra.Command) bool {
	if changed(cmd, "state") && !isUUID(f.state) {
		return true
	}
	if changed(cmd, "cycle") && !isNone(f.cycle) && !isUUID(f.cycle) {
		return true
	}
	return (changed(cmd, "label") && hasNonUUIDToken(f.labels)) ||
		(changed(cmd, "add-label") && hasNonUUIDToken(f.addLabels)) ||
		(changed(cmd, "remove-label") && hasNonUUIDToken(f.removeLabels))
}

func (f *issueFields) needsCurrentProject(cmd *cobra.Command) bool {
	// Even a UUID milestone requires projectID != "" inside issueFields.apply.
	return changed(cmd, "milestone") && !isNone(f.milestone) && !changed(cmd, "project")
}

func newIssueUpdateCmd() *cobra.Command {
	var (
		f    issueFields
		team string
	)
	c := &cobra.Command{
		Use:     "update [issue]",
		Aliases: []string{"edit"},
		Short:   "Change an issue's fields (only the flags you pass)",
		Long: `Change only the fields you pass. Use "none" to clear assignee, project,
milestone, cycle, parent or due date.

Examples:
  linear issue update ENG-123 --state "In Review" --assignee jane@acme.com
  linear issue update ENG-123 --add-label needs-qa --remove-label wip
  linear issue update ENG-123 --priority high --due 2026-12-31 --cycle next
  linear issue update ENG-123 -F notes.md          # replace the description
  linear issue update ENG-123 --move-to-team OPS`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := issueRef(args)
			if err != nil {
				return err
			}
			if team == "" && !changed(cmd, "title", "description", "description-file", "assignee", "state", "priority", "estimate", "due", "project", "milestone", "cycle", "parent", "label", "add-label", "remove-label") {
				return fmt.Errorf("nothing to change; pass at least one field flag (see --help)")
			}
			targetID, teamID, projectID := id, "", ""
			if (team == "" && f.needsCurrentTeam(cmd)) || f.needsCurrentProject(cmd) {
				current, err := lc.Issue(id)
				if err != nil {
					return err
				}
				targetID = current.ID
				teamID = current.Team.ID
				if current.Project != nil {
					projectID = current.Project.ID
				}
			}
			input := map[string]any{}
			if team != "" {
				t, err := resolveTeam(team)
				if err != nil {
					return err
				}
				input["teamId"], teamID = t.ID, t.ID
			}
			if err := f.apply(cmd, input, teamID, projectID); err != nil {
				return err
			}
			if len(input) == 0 {
				return fmt.Errorf("nothing to change; pass at least one field flag (see --help)")
			}
			issue, err := lc.UpdateIssue(targetID, input)
			if err != nil {
				return err
			}
			info("Updated %s", issue.Identifier)
			return renderIssueResult(issue)
		},
	}
	f.register(c, true)
	c.Flags().StringVar(&team, "move-to-team", "", "Move the issue to another team")
	return mutating(c)
}

func newIssueMoveCmd() *cobra.Command {
	return mutating(&cobra.Command{
		Use:     "move [issue] <state>",
		Aliases: []string{"status", "transition"},
		Short:   "Change an issue's workflow state",
		Long: `Move an issue to a workflow state by name ("In Review") or type (started,
completed, ...). With one argument, moves the git branch's issue.

Examples:
  linear issue move ENG-123 "In Review"
  linear issue move done`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, rest, err := issueArgs(args, 1)
			if err != nil {
				return err
			}
			return moveIssue(id, rest[0])
		},
	})
}

func moveIssue(id, state string) error {
	return moveIssueOpt(id, state, false)
}

func moveIssueOpt(id, state string, assign bool) error {
	var assigneeID string
	if assign {
		me, err := viewer()
		if err != nil {
			return err
		}
		assigneeID = me.ID
	}
	issue, err := lc.Issue(id)
	if err != nil {
		return err
	}
	st, err := resolveState(issue.Team.ID, state)
	if err != nil {
		return err
	}
	already := issue.State != nil && issue.State.ID == st.ID
	input := map[string]any{}
	if assign {
		input["assigneeId"] = assigneeID
	}
	if !already {
		input["stateId"] = st.ID
	}
	if len(input) == 0 {
		info("%s is already %s", issue.Identifier, issue.State.Name)
		return renderIssueResult(issue)
	}
	updated, err := lc.UpdateIssue(issue.ID, input)
	if err != nil {
		return err
	}
	if already {
		info("%s is already %s", issue.Identifier, issue.State.Name)
		return renderIssueResult(updated)
	}
	from := "-"
	if issue.State != nil {
		from = issue.State.Name
	}
	info("%s: %s -> %s", updated.Identifier, from, updated.State.Name)
	return renderIssueResult(updated)
}

func newIssueStateShortcut(use, stateType, short string) *cobra.Command {
	var assign bool
	c := &cobra.Command{
		Use:   use + " [issue]",
		Short: short,
		Long:  short + ". Without an argument, uses the issue named in the current git branch.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := issueRef(args)
			if err != nil {
				return err
			}
			return moveIssueOpt(id, stateType, assign)
		},
	}
	if use == "start" {
		c.Flags().BoolVar(&assign, "assign", false, "Also assign the issue to yourself")
	}
	return mutating(c)
}

func newIssueAssignCmd() *cobra.Command {
	return mutating(&cobra.Command{
		Use:   "assign [issue] <user>",
		Short: "Assign an issue (@me, email, name, or none to unassign)",
		Args:  cobra.RangeArgs(1, 2),
		Example: `  linear issue assign ENG-123 @me
  linear issue assign ENG-123 jane@acme.com
  linear issue assign ENG-123 none`,
		RunE: func(cmd *cobra.Command, args []string) error {
			id, rest, err := issueArgs(args, 1)
			if err != nil {
				return err
			}
			uid, err := resolveUser(rest[0])
			if err != nil {
				return err
			}
			issue, err := lc.UpdateIssue(id, map[string]any{"assigneeId": nilIfEmpty(uid)})
			if err != nil {
				return err
			}
			if issue.Assignee == nil {
				info("Unassigned %s", issue.Identifier)
			} else {
				info("Assigned %s to %s", issue.Identifier, userName(issue.Assignee))
			}
			return renderIssueResult(issue)
		},
	})
}

func newIssueDeleteCmd() *cobra.Command {
	var yes, permanent bool
	c := &cobra.Command{
		Use:   "delete <issue>",
		Short: "Move an issue to the trash (restorable for 30 days; --permanent skips the trash)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := issueRef(args)
			if err != nil {
				return err
			}
			issue, err := lc.Issue(id)
			if err != nil {
				return err
			}
			what := "Move " + issue.Identifier + " (" + truncate(issue.Title, 50) + ") to the trash?"
			if permanent {
				what = "Permanently delete " + issue.Identifier + " (" + truncate(issue.Title, 50) + ")? This cannot be undone."
			}
			if err := confirm(what, yes); err != nil {
				return err
			}
			if err := lc.DeleteIssue(issue.ID, permanent); err != nil {
				return err
			}
			if permanent {
				info("Permanently deleted %s", issue.Identifier)
			} else {
				info("Moved %s to the trash (restore with 'linear issue unarchive %s')", issue.Identifier, issue.Identifier)
			}
			return nil
		},
	}
	c.Flags().BoolVarP(&yes, "yes", "y", false, "Skip the confirmation prompt")
	c.Flags().BoolVar(&permanent, "permanent", false, "Delete permanently instead of trashing (needs admin)")
	return mutating(c)
}

func newIssueArchiveCmd(archive bool) *cobra.Command {
	use, short := "archive", "Archive an issue"
	if !archive {
		use, short = "unarchive", "Unarchive an issue, or restore it from the trash"
	}
	return mutating(&cobra.Command{
		Use:     use + " <issue>",
		Aliases: map[bool][]string{false: {"restore"}}[archive],
		Short:   short,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := issueRef(args)
			if err != nil {
				return err
			}
			if archive {
				err = lc.ArchiveIssue(id)
			} else {
				err = lc.UnarchiveIssue(id)
			}
			if err != nil {
				return err
			}
			info("%sd %s", strings.ToUpper(use[:1])+use[1:], id)
			return printResult(use+"d", map[string]any{"issue": id})
		},
	})
}
