package cmd

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/piyush-gambhir/linear-cli/cli-go/internal/client"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/recent"
)

var (
	uuidRe        = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	identifierRe  = regexp.MustCompile(`(?i)\b([a-z][a-z0-9]{0,9}-[0-9]{1,7})\b`)
	issueURLRe    = regexp.MustCompile(`(?i)linear\.app/[^/]+/issue/([a-z][a-z0-9]{0,9}-[0-9]+)`)
	projectURLRe  = regexp.MustCompile(`(?i)linear\.app/[^/]+/project/[^/?#]*?-?([0-9a-f]{12})(?:[/?#]|$)`)
	projectSlugRe = regexp.MustCompile(`^[0-9a-f]{12}$`)
	numberRe      = regexp.MustCompile(`^[0-9]+$`)
)

func isUUID(s string) bool { return uuidRe.MatchString(s) }

var (
	teamCache  = map[string]*client.Team{}
	viewerMemo *client.User
)

func viewer() (*client.User, error) {
	if viewerMemo != nil {
		return viewerMemo, nil
	}
	u, err := lc.Viewer()
	if err != nil {
		return nil, err
	}
	viewerMemo = u
	return u, nil
}

// defaultTeamRef is the team named by --team, LINEAR_TEAM or the profile.
func defaultTeamRef() string { return activeProfile.Team }

// resolveTeam finds a team by key, name or id. An empty ref uses the default
// team; with no default and exactly one team in the workspace, that team.
func resolveTeam(ref string) (*client.Team, error) {
	if ref == "" {
		ref = defaultTeamRef()
	}
	if t, ok := teamCache[strings.ToLower(ref)]; ok {
		return t, nil
	}
	var team *client.Team
	switch {
	case ref == "":
		teams, err := lc.Teams(nil, false, 0)
		if err != nil {
			return nil, err
		}
		if len(teams) != 1 {
			keys := make([]string, 0, len(teams))
			for _, t := range teams {
				keys = append(keys, t.Key)
			}
			return nil, fmt.Errorf("no team given: pass --team (one of %s), set LINEAR_TEAM, or save a default with 'linear config set team <KEY>'", strings.Join(keys, ", "))
		}
		team = &teams[0]
	case isUUID(ref):
		t, err := lc.Team(ref)
		if err != nil {
			return nil, err
		}
		team = t
	default:
		teams, err := lc.Teams(map[string]any{"or": []any{
			map[string]any{"key": map[string]any{"eqIgnoreCase": ref}},
			map[string]any{"name": map[string]any{"eqIgnoreCase": ref}},
		}}, false, 0)
		if err != nil {
			return nil, err
		}
		switch len(teams) {
		case 0:
			return nil, fmt.Errorf("team %q not found (see 'linear team list')", ref)
		case 1:
			team = &teams[0]
		default:
			for i := range teams {
				if strings.EqualFold(teams[i].Key, ref) {
					team = &teams[i]
				}
			}
			if team == nil {
				return nil, fmt.Errorf("team %q is ambiguous; use its key", ref)
			}
		}
	}
	teamCache[strings.ToLower(ref)] = team
	return team, nil
}

// resolveTeams resolves multiple team refs while batching uncached lookups
// into a single teams query.
func resolveTeams(refs []string) ([]*client.Team, error) {
	resolved := make([]string, len(refs))
	var ors []any
	var toLookup []string
	seen := map[string]bool{}
	for i, r := range refs {
		if r == "" {
			r = defaultTeamRef()
		}
		resolved[i] = r
		if _, ok := teamCache[strings.ToLower(r)]; ok || r == "" {
			continue
		}
		key := strings.ToLower(r)
		if seen[key] {
			continue
		}
		seen[key] = true
		toLookup = append(toLookup, r)
		if isUUID(r) {
			ors = append(ors, map[string]any{"id": map[string]any{"eq": r}})
		} else {
			ors = append(ors,
				map[string]any{"key": map[string]any{"eqIgnoreCase": r}},
				map[string]any{"name": map[string]any{"eqIgnoreCase": r}},
			)
		}
	}
	if len(toLookup) > 0 {
		fetched, err := lc.Teams(map[string]any{"or": ors}, false, 0)
		if err != nil {
			return nil, err
		}
		for _, ref := range toLookup {
			var team *client.Team
			if isUUID(ref) {
				for i := range fetched {
					if strings.EqualFold(fetched[i].ID, ref) {
						team = &fetched[i]
						break
					}
				}
				if team == nil {
					t, err := lc.Team(ref)
					if err != nil {
						return nil, err
					}
					team = t
				}
			} else {
				var matched []*client.Team
				for i := range fetched {
					if strings.EqualFold(fetched[i].Key, ref) || strings.EqualFold(fetched[i].Name, ref) {
						matched = append(matched, &fetched[i])
					}
				}
				switch len(matched) {
				case 0:
					return nil, fmt.Errorf("team %q not found (see 'linear team list')", ref)
				case 1:
					team = matched[0]
				default:
					for _, t := range matched {
						if strings.EqualFold(t.Key, ref) {
							team = t
						}
					}
					if team == nil {
						return nil, fmt.Errorf("team %q is ambiguous; use its key", ref)
					}
				}
			}
			teamCache[strings.ToLower(ref)] = team
		}
	}
	out := make([]*client.Team, len(refs))
	for i, r := range resolved {
		if r == "" {
			t, err := resolveTeam("")
			if err != nil {
				return nil, err
			}
			out[i] = t
			continue
		}
		out[i] = teamCache[strings.ToLower(r)]
	}
	return out, nil
}

// resolveUser accepts @me/me, an email, a display name or name, or an id.
// It returns "" for none/unassigned.
func resolveUser(ref string) (string, error) {
	_, id, err := resolveUserRecord(ref)
	return id, err
}

// resolveUserRecord behaves like resolveUser and also returns the fetched user
// record when a query was needed so callers can avoid a duplicate user(id) lookup.
func resolveUserRecord(ref string) (*client.User, string, error) {
	ref = strings.TrimSpace(ref)
	switch strings.ToLower(ref) {
	case "", "none", "null", "unassigned", "-":
		return nil, "", nil
	case "@me", "me", "self":
		u, err := viewer()
		if err != nil {
			return nil, "", err
		}
		return u, u.ID, nil
	}
	if isUUID(ref) {
		return nil, ref, nil
	}
	var filter map[string]any
	if strings.Contains(ref, "@") {
		filter = map[string]any{"email": map[string]any{"eqIgnoreCase": ref}}
	} else {
		filter = map[string]any{"or": []any{
			map[string]any{"displayName": map[string]any{"eqIgnoreCase": ref}},
			map[string]any{"name": map[string]any{"eqIgnoreCase": ref}},
		}}
	}
	users, err := lc.Users(filter, false, 10)
	if err != nil {
		return nil, "", err
	}
	if len(users) == 0 && !strings.Contains(ref, "@") {
		users, err = lc.Users(map[string]any{"or": []any{
			map[string]any{"displayName": map[string]any{"containsIgnoreCase": ref}},
			map[string]any{"name": map[string]any{"containsIgnoreCase": ref}},
		}}, false, 10)
		if err != nil {
			return nil, "", err
		}
	}
	switch len(users) {
	case 0:
		return nil, "", fmt.Errorf("user %q not found (see 'linear user list')", ref)
	case 1:
		return &users[0], users[0].ID, nil
	default:
		var names []string
		for _, u := range users {
			names = append(names, fmt.Sprintf("%s <%s>", u.DisplayName, u.Email))
		}
		return nil, "", fmt.Errorf("user %q matches several people: %s; use an email", ref, strings.Join(names, ", "))
	}
}

// resolveUsers resolves multiple user refs using batched users queries with
// limit 0 so multi-member matches are not truncated before ambiguity checks.
func resolveUsers(refs []string) ([]string, error) {
	out := make([]string, len(refs))
	var toLookup []string
	var ors []any
	seen := map[string]bool{}
	for i, raw := range refs {
		ref := strings.TrimSpace(raw)
		switch strings.ToLower(ref) {
		case "", "none", "null", "unassigned", "-":
			out[i] = ""
			continue
		case "@me", "me", "self":
			u, err := viewer()
			if err != nil {
				return nil, err
			}
			out[i] = u.ID
			continue
		}
		if isUUID(ref) {
			out[i] = ref
			continue
		}
		key := strings.ToLower(ref)
		if seen[key] {
			continue
		}
		seen[key] = true
		toLookup = append(toLookup, ref)
		if strings.Contains(ref, "@") {
			ors = append(ors, map[string]any{"email": map[string]any{"eqIgnoreCase": ref}})
		} else {
			ors = append(ors,
				map[string]any{"displayName": map[string]any{"eqIgnoreCase": ref}},
				map[string]any{"name": map[string]any{"eqIgnoreCase": ref}},
			)
		}
	}
	resolved := map[string]string{}
	if len(toLookup) > 0 {
		exactUsers, err := lc.Users(map[string]any{"or": ors}, false, 0)
		if err != nil {
			return nil, err
		}
		matchesByKey := make(map[string][]client.User, len(toLookup))
		var fallbackRefs []string
		var fallbackOrs []any
		for _, ref := range toLookup {
			key := strings.ToLower(ref)
			isEmail := strings.Contains(ref, "@")
			var matches []client.User
			for _, u := range exactUsers {
				if isEmail {
					if strings.EqualFold(u.Email, ref) {
						matches = append(matches, u)
					}
				} else if strings.EqualFold(u.DisplayName, ref) || strings.EqualFold(u.Name, ref) {
					matches = append(matches, u)
				}
			}
			matchesByKey[key] = matches
			if len(matches) == 0 && !isEmail {
				fallbackRefs = append(fallbackRefs, ref)
				fallbackOrs = append(fallbackOrs,
					map[string]any{"displayName": map[string]any{"containsIgnoreCase": ref}},
					map[string]any{"name": map[string]any{"containsIgnoreCase": ref}},
				)
			}
		}
		if len(fallbackRefs) > 0 {
			fbUsers, err := lc.Users(map[string]any{"or": fallbackOrs}, false, 0)
			if err != nil {
				return nil, err
			}
			for _, ref := range fallbackRefs {
				key := strings.ToLower(ref)
				var matches []client.User
				for _, u := range fbUsers {
					if strings.Contains(strings.ToLower(u.DisplayName), key) || strings.Contains(strings.ToLower(u.Name), key) {
						matches = append(matches, u)
					}
				}
				matchesByKey[key] = matches
			}
		}
		for _, ref := range toLookup {
			matches := matchesByKey[strings.ToLower(ref)]
			switch len(matches) {
			case 0:
				return nil, fmt.Errorf("user %q not found (see 'linear user list')", ref)
			case 1:
				resolved[strings.ToLower(ref)] = matches[0].ID
			default:
				var names []string
				for _, u := range matches {
					names = append(names, fmt.Sprintf("%s <%s>", u.DisplayName, u.Email))
				}
				return nil, fmt.Errorf("user %q matches several people: %s; use an email", ref, strings.Join(names, ", "))
			}
		}
	}
	for i, raw := range refs {
		ref := strings.TrimSpace(raw)
		switch strings.ToLower(ref) {
		case "", "none", "null", "unassigned", "-", "@me", "me", "self":
			continue
		}
		if isUUID(ref) {
			continue
		}
		out[i] = resolved[strings.ToLower(ref)]
	}
	return out, nil
}

var stateTypes = map[string]bool{"triage": true, "backlog": true, "unstarted": true, "started": true, "completed": true, "canceled": true}

func teamStates(teamID string) ([]client.WorkflowState, error) {
	return lc.WorkflowStates(map[string]any{"team": map[string]any{"id": map[string]any{"eq": teamID}}}, 0)
}

// resolveState matches a team's workflow state by name, then by type (the
// first state of that type by position), then by id.
func resolveState(teamID, ref string) (*client.WorkflowState, error) {
	if isUUID(ref) {
		return &client.WorkflowState{ID: ref}, nil
	}
	states, err := teamStates(teamID)
	if err != nil {
		return nil, err
	}
	for i := range states {
		if strings.EqualFold(states[i].Name, ref) {
			return &states[i], nil
		}
	}
	want := strings.ToLower(ref)
	switch want {
	case "todo", "to do":
		want = "unstarted"
	case "done", "complete":
		want = "completed"
	case "cancelled":
		want = "canceled"
	case "in progress", "inprogress", "start":
		want = "started"
	}
	var best *client.WorkflowState
	for i := range states {
		if states[i].Type == want && (best == nil || states[i].Position < best.Position) {
			best = &states[i]
		}
	}
	if best != nil {
		return best, nil
	}
	var names []string
	for _, s := range states {
		names = append(names, fmt.Sprintf("%s (%s)", s.Name, s.Type))
	}
	return nil, fmt.Errorf("state %q not found in this team; states: %s", ref, strings.Join(names, ", "))
}

// resolveLabelGroups resolves multiple label flag slices in a single API query
// while keeping each group's resolved IDs (and inline UUIDs) in original order.
func resolveLabelGroups(teamID string, groups ...[]string) ([][]string, error) {
	type token struct {
		raw  string
		uuid bool
	}
	parsed := make([][]token, len(groups))
	seen := map[string]bool{}
	var lookup []string
	for i, names := range groups {
		for _, n := range names {
			for _, part := range strings.Split(n, ",") {
				part = strings.TrimSpace(part)
				switch {
				case part == "":
				case isUUID(part):
					parsed[i] = append(parsed[i], token{raw: part, uuid: true})
				default:
					parsed[i] = append(parsed[i], token{raw: part})
					key := strings.ToLower(part)
					if !seen[key] {
						seen[key] = true
						lookup = append(lookup, part)
					}
				}
			}
		}
	}
	out := make([][]string, len(groups))
	if len(lookup) == 0 {
		for i, toks := range parsed {
			for _, tok := range toks {
				out[i] = append(out[i], tok.raw)
			}
		}
		return out, nil
	}
	// A label this CLI just created is used directly; Linear's list may not
	// show it yet.
	fromRecent := func(n string) string {
		workspace := ""
		for _, e := range recent.Lookup(recentScope(), "label", n) {
			if e.TeamID == "" && workspace == "" {
				workspace = e.ID
			} else if e.TeamID != "" && (teamID == "" || e.TeamID == teamID) {
				return e.ID
			}
		}
		return workspace
	}
	var ors []any
	for _, n := range lookup {
		ors = append(ors, map[string]any{"name": map[string]any{"eqIgnoreCase": n}})
	}
	resolved := map[string]string{}
	var missing string
	err := retryLookup(func() (bool, error) {
		labels, err := lc.Labels(map[string]any{"or": ors}, false, 0)
		if err != nil {
			return false, err
		}
		clear(resolved)
		missing = ""
		for _, n := range lookup {
			var match, workspace string
			for _, l := range labels {
				if !strings.EqualFold(l.Name, n) || l.IsGroup {
					continue
				}
				if l.Team == nil {
					workspace = l.ID
				} else if teamID == "" || l.Team.ID == teamID {
					match = l.ID
				}
			}
			if match == "" {
				match = fromRecent(n)
			}
			if match == "" {
				match = workspace
			}
			if match == "" {
				missing = n
				return false, nil
			}
			resolved[strings.ToLower(n)] = match
		}
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	if missing != "" {
		return nil, fmt.Errorf("label %q not found for this team (see 'linear label list'; create it with 'linear label create')", missing)
	}
	for i, toks := range parsed {
		for _, tok := range toks {
			if tok.uuid {
				out[i] = append(out[i], tok.raw)
			} else {
				out[i] = append(out[i], resolved[strings.ToLower(tok.raw)])
			}
		}
	}
	return out, nil
}

// resolveProject accepts a project id, slug id, URL or exact name.
// Linear's filtered lists can miss a resource for several seconds after it is
// created (fetching by id is always current), so a name that is not found is
// retried for a few seconds before it is reported missing.
var lookupRetryDelays = []time.Duration{500 * time.Millisecond, time.Second, time.Second, 1500 * time.Millisecond, 2 * time.Second}

// retryLookup calls find until it reports found or the retries run out.
func retryLookup(find func() (bool, error)) error {
	for attempt := 0; ; attempt++ {
		found, err := find()
		if err != nil || found || attempt == len(lookupRetryDelays) {
			return err
		}
		time.Sleep(lookupRetryDelays[attempt])
	}
}

// recentScope identifies the saved login for the recent-creations cache. With
// a credential from the environment or --api-key there is no stable name to
// key on, so the cache is not used (lookups still retry).
func recentScope() string {
	if activeProfileName != "" && credentialSource() == "profile" {
		return "profile:" + activeProfileName
	}
	return ""
}

func remember(kind, name, id, teamID string) {
	recent.Add(recent.Entry{Scope: recentScope(), Kind: kind, Name: name, ID: id, TeamID: teamID})
}

func rememberLabel(l *client.Label) {
	team := ""
	if l.Team != nil {
		team = l.Team.ID
	}
	remember("label", l.Name, l.ID, team)
}

// directProjectRef extracts a project UUID or 12-char hex slug directly from
// a UUID, slug, or Linear project URL without making an API call.
func directProjectRef(ref string) (string, bool) {
	ref = strings.TrimSpace(ref)
	if m := projectURLRe.FindStringSubmatch(ref); m != nil {
		ref = m[1]
	}
	if isUUID(ref) || projectSlugRe.MatchString(ref) {
		return ref, true
	}
	return "", false
}

// projectIDFor returns a UUID/slug directly for commands whose GraphQL field
// accepts both, falling back to resolveProject for names.
func projectIDFor(ref string) (string, error) {
	if id, ok := directProjectRef(ref); ok {
		return id, nil
	}
	p, err := resolveProject(ref)
	if err != nil {
		return "", err
	}
	return p.ID, nil
}

func resolveProject(ref string) (*client.Project, error) {
	p, _, err := resolveProjectDetail(ref)
	return p, err
}

// resolveProjectDetail behaves like resolveProject and reports whether p
// already includes projectDetailFields (fetched via lc.Project) rather than
// the shorter projectFields (fetched via lc.Projects).
func resolveProjectDetail(ref string) (*client.Project, bool, error) {
	ref = strings.TrimSpace(ref)
	if id, ok := directProjectRef(ref); ok {
		p, err := lc.Project(id)
		return p, err == nil, err
	}
	for _, e := range recent.Lookup(recentScope(), "project", ref) {
		if p, err := lc.Project(e.ID); err == nil && strings.EqualFold(p.Name, ref) {
			return p, true, nil
		}
	}
	var projects []client.Project
	if err := retryLookup(func() (bool, error) {
		var err error
		projects, err = lc.Projects(map[string]any{"name": map[string]any{"eqIgnoreCase": ref}}, "", false, 5)
		return len(projects) > 0, err
	}); err != nil {
		return nil, false, err
	}
	switch len(projects) {
	case 0:
		return nil, false, fmt.Errorf("project %q not found (see 'linear project list')", ref)
	case 1:
		return &projects[0], false, nil
	default:
		return nil, false, fmt.Errorf("project name %q matches %d projects; use its id or URL", ref, len(projects))
	}
}

// resolveCycle accepts current/active, next, previous, a cycle number or an id.
func resolveCycle(teamID, ref string) (*client.Cycle, error) {
	if isUUID(ref) {
		return lc.Cycle(ref)
	}
	filter := map[string]any{"team": map[string]any{"id": map[string]any{"eq": teamID}}}
	switch strings.ToLower(ref) {
	case "current", "active":
		filter["isActive"] = map[string]any{"eq": true}
	case "next", "upcoming":
		filter["isNext"] = map[string]any{"eq": true}
	case "previous", "prev", "last":
		filter["isPrevious"] = map[string]any{"eq": true}
	default:
		n, err := strconv.Atoi(strings.TrimPrefix(strings.ToLower(ref), "cycle "))
		if err != nil {
			filter["name"] = map[string]any{"eqIgnoreCase": ref}
		} else {
			filter["number"] = map[string]any{"eq": n}
		}
	}
	cycles, err := lc.Cycles(filter, false, 1)
	if err != nil {
		return nil, err
	}
	if len(cycles) == 0 {
		return nil, fmt.Errorf("cycle %q not found for this team (cycles may be disabled)", ref)
	}
	return &cycles[0], nil
}

func resolveMilestone(projectID, ref string) (string, error) {
	if isUUID(ref) {
		return ref, nil
	}
	if es := recent.Lookup(recentScope(), "milestone:"+projectID, ref); len(es) > 0 {
		return es[0].ID, nil
	}
	var id string
	if err := retryLookup(func() (bool, error) {
		ms, err := lc.Milestones(projectID, 0)
		if err != nil {
			return false, err
		}
		for _, m := range ms {
			if strings.EqualFold(m.Name, ref) {
				id = m.ID
				return true, nil
			}
		}
		return false, nil
	}); err != nil {
		return "", err
	}
	if id == "" {
		return "", fmt.Errorf("milestone %q not found in the project (see 'linear milestone list --project ...')", ref)
	}
	return id, nil
}

// issueRef normalizes an issue argument: an identifier (ENG-123), a Linear
// issue URL, a bare number in the default team, an id, or @git / nothing for
// the issue named in the current git branch.
func issueRef(args []string) (string, error) {
	ref := ""
	if len(args) > 0 {
		ref = strings.TrimSpace(args[0])
	}
	if ref == "" || ref == "@git" || ref == "." {
		return issueFromGitBranch()
	}
	if m := issueURLRe.FindStringSubmatch(ref); m != nil {
		return strings.ToUpper(m[1]), nil
	}
	if isUUID(ref) {
		return ref, nil
	}
	if numberRe.MatchString(ref) {
		team, err := resolveTeam("")
		if err != nil {
			return "", fmt.Errorf("a bare issue number needs a team: %w", err)
		}
		return team.Key + "-" + ref, nil
	}
	if identifierRe.MatchString(ref) {
		return strings.ToUpper(ref), nil
	}
	return "", fmt.Errorf("%q is not an issue identifier (like ENG-123), URL or id", ref)
}

func gitBranch() (string, error) {
	out, err := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("no issue given and the current directory is not a git repository; pass an issue like ENG-123")
	}
	return strings.TrimSpace(string(out)), nil
}

func issueFromGitBranch() (string, error) {
	branch, err := gitBranch()
	if err != nil {
		return "", err
	}
	if m := identifierRe.FindStringSubmatch(branch); m != nil {
		id := strings.ToUpper(m[1])
		info("Using %s from git branch %q", id, branch)
		return id, nil
	}
	issue, err := lc.IssueByBranch(branch)
	if err != nil {
		return "", fmt.Errorf("no issue given and git branch %q names no Linear issue; pass an issue like ENG-123", branch)
	}
	info("Using %s (linked to git branch %q)", issue.Identifier, branch)
	return issue.Identifier, nil
}

var priorityNames = map[string]int{
	"none": 0, "no": 0, "0": 0,
	"urgent": 1, "1": 1,
	"high": 2, "2": 2,
	"medium": 3, "normal": 3, "3": 3,
	"low": 4, "4": 4,
}

func parsePriority(s string) (int, error) {
	if p, ok := priorityNames[strings.ToLower(strings.TrimSpace(s))]; ok {
		return p, nil
	}
	return 0, fmt.Errorf("invalid priority %q (use none, urgent, high, medium, low or 0-4)", s)
}

func isNone(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "none", "null", "-", "":
		return true
	}
	return false
}
