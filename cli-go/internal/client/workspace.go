package client

const userFields = `id name displayName email active admin guest isMe timezone title url createdAt lastSeen`

const teamFields = `id key name description private timezone issueCount cyclesEnabled triageEnabled createdAt archivedAt
activeCycle { id number name } parent { id key name }`

const stateFields = `id name type color position description team { id key name }`

const labelFields = `id name color description isGroup createdAt archivedAt parent { id name } team { id key name }`

const cycleFields = `id number name description startsAt endsAt completedAt progress isActive isFuture isPast isNext isPrevious team { id key name }`

func (c *Client) Viewer() (*User, error) {
	var out User
	err := c.QueryField(`query { viewer { `+userFields+` } }`, nil, "viewer", &out)
	return &out, err
}

func (c *Client) Organization() (*Organization, error) {
	var out Organization
	err := c.QueryField(`query { organization { id name urlKey userCount createdAt logoUrl gitBranchFormat roadmapEnabled samlEnabled } }`, nil, "organization", &out)
	return &out, err
}

func (c *Client) RateLimit() (*RateLimit, error) {
	var out RateLimit
	err := c.QueryField(`query { rateLimitStatus { identifier kind limits { type allowedAmount remainingAmount requestedAmount period reset } } }`, nil, "rateLimitStatus", &out)
	return &out, err
}

func (c *Client) Users(filter map[string]any, includeDisabled bool, limit int) ([]User, error) {
	q := `query($first: Int, $after: String, $filter: UserFilter, $dis: Boolean) {
  users(first: $first, after: $after, filter: $filter, includeDisabled: $dis) { nodes { ` + userFields + ` } pageInfo { hasNextPage endCursor } } }`
	return Paginate[User](c, q, map[string]any{"filter": nilIfEmpty(filter), "dis": includeDisabled}, []string{"users"}, limit)
}

func (c *Client) User(id string) (*User, error) {
	var out User
	err := c.QueryField(`query($id: String!) { user(id: $id) { `+userFields+` } }`, map[string]any{"id": id}, "user", &out)
	if err != nil {
		return nil, wrapNotFound(err, "user "+id)
	}
	return &out, nil
}

func (c *Client) Teams(filter map[string]any, includeArchived bool, limit int) ([]Team, error) {
	q := `query($first: Int, $after: String, $filter: TeamFilter, $arch: Boolean) {
  teams(first: $first, after: $after, filter: $filter, includeArchived: $arch) { nodes { ` + teamFields + ` } pageInfo { hasNextPage endCursor } } }`
	return Paginate[Team](c, q, map[string]any{"filter": nilIfEmpty(filter), "arch": includeArchived}, []string{"teams"}, limit)
}

func (c *Client) Team(id string) (*Team, error) {
	var out Team
	err := c.QueryField(`query($id: String!) { team(id: $id) { `+teamFields+` } }`, map[string]any{"id": id}, "team", &out)
	if err != nil {
		return nil, wrapNotFound(err, "team "+id)
	}
	return &out, nil
}

func (c *Client) TeamMembers(teamID string, limit int) ([]User, error) {
	q := `query($id: String!, $first: Int, $after: String) { team(id: $id) { members(first: $first, after: $after) {
  nodes { ` + userFields + ` } pageInfo { hasNextPage endCursor } } } }`
	items, err := Paginate[User](c, q, map[string]any{"id": teamID}, []string{"team", "members"}, limit)
	return items, wrapNotFound(err, "team "+teamID)
}

func (c *Client) WorkflowStates(filter map[string]any, limit int) ([]WorkflowState, error) {
	q := `query($first: Int, $after: String, $filter: WorkflowStateFilter) {
  workflowStates(first: $first, after: $after, filter: $filter) { nodes { ` + stateFields + ` } pageInfo { hasNextPage endCursor } } }`
	return Paginate[WorkflowState](c, q, map[string]any{"filter": nilIfEmpty(filter)}, []string{"workflowStates"}, limit)
}

func (c *Client) Labels(filter map[string]any, includeArchived bool, limit int) ([]Label, error) {
	q := `query($first: Int, $after: String, $filter: IssueLabelFilter, $arch: Boolean) {
  issueLabels(first: $first, after: $after, filter: $filter, includeArchived: $arch) { nodes { ` + labelFields + ` } pageInfo { hasNextPage endCursor } } }`
	return Paginate[Label](c, q, map[string]any{"filter": nilIfEmpty(filter), "arch": includeArchived}, []string{"issueLabels"}, limit)
}

func (c *Client) CreateLabel(input map[string]any) (*Label, error) {
	var out Label
	err := c.MutatePayload(`mutation($input: IssueLabelCreateInput!) { issueLabelCreate(input: $input) { success issueLabel { `+labelFields+` } } }`,
		map[string]any{"input": input}, "issueLabelCreate", "issueLabel", &out)
	return &out, err
}

func (c *Client) UpdateLabel(id string, input map[string]any) (*Label, error) {
	var out Label
	err := c.MutatePayload(`mutation($id: String!, $input: IssueLabelUpdateInput!) { issueLabelUpdate(id: $id, input: $input) { success issueLabel { `+labelFields+` } } }`,
		map[string]any{"id": id, "input": input}, "issueLabelUpdate", "issueLabel", &out)
	return &out, err
}

func (c *Client) DeleteLabel(id string) error {
	return c.MutatePayload(`mutation($id: String!) { issueLabelDelete(id: $id) { success } }`, map[string]any{"id": id}, "issueLabelDelete", "", nil)
}

func (c *Client) Cycles(filter map[string]any, includeArchived bool, limit int) ([]Cycle, error) {
	q := `query($first: Int, $after: String, $filter: CycleFilter, $arch: Boolean) {
  cycles(first: $first, after: $after, filter: $filter, includeArchived: $arch) { nodes { ` + cycleFields + ` } pageInfo { hasNextPage endCursor } } }`
	return Paginate[Cycle](c, q, map[string]any{"filter": nilIfEmpty(filter), "arch": includeArchived}, []string{"cycles"}, limit)
}

func (c *Client) Cycle(id string) (*Cycle, error) {
	var out Cycle
	err := c.QueryField(`query($id: String!) { cycle(id: $id) { `+cycleFields+` } }`, map[string]any{"id": id}, "cycle", &out)
	if err != nil {
		return nil, wrapNotFound(err, "cycle "+id)
	}
	return &out, nil
}
