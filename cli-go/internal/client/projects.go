package client

const projectFields = `id name slugId description url icon color state priority priorityLabel health progress startDate targetDate
createdAt updatedAt completedAt canceledAt archivedAt status { id name type } lead { id name displayName email }
teams(first: 20) { nodes { id key name } }`

const projectDetailFields = projectFields + ` content members(first: 50) { nodes { id name displayName email } }
projectMilestones(first: 50) { nodes { id name description targetDate progress status sortOrder } }`

const milestoneFields = `id name description targetDate progress status sortOrder project { id name }`

const projectUpdateFields = `id body health url createdAt editedAt user { id name displayName email } project { id name }`

const documentFields = `id title slugId url icon createdAt updatedAt creator { id name displayName email } updatedBy { id name displayName email }
project { id name } issue { id identifier title } team { id key name }`

const initiativeFields = `id name slugId description status health targetDate url createdAt updatedAt owner { id name displayName email }`

func (c *Client) Projects(filter map[string]any, orderByField string, includeArchived bool, limit int) ([]Project, error) {
	q := `query($first: Int, $after: String, $filter: ProjectFilter, $orderBy: PaginationOrderBy, $arch: Boolean) {
  projects(first: $first, after: $after, filter: $filter, orderBy: $orderBy, includeArchived: $arch) { nodes { ` + projectFields + ` } pageInfo { hasNextPage endCursor } } }`
	return Paginate[Project](c, q, map[string]any{"filter": nilIfEmpty(filter), "orderBy": orderBy(orderByField), "arch": includeArchived}, []string{"projects"}, limit)
}

func (c *Client) Project(id string) (*Project, error) {
	var out Project
	err := c.QueryField(`query($id: String!) { project(id: $id) { `+projectDetailFields+` } }`, map[string]any{"id": id}, "project", &out)
	if err != nil {
		return nil, wrapNotFound(err, "project "+id)
	}
	return &out, nil
}

func (c *Client) ProjectIssues(projectID string, filter map[string]any, limit int) ([]Issue, error) {
	q := `query($id: String!, $first: Int, $after: String, $filter: IssueFilter) { project(id: $id) { issues(first: $first, after: $after, filter: $filter) {
  nodes { ` + IssueFields + ` } pageInfo { hasNextPage endCursor } } } }`
	items, err := Paginate[Issue](c, q, map[string]any{"id": projectID, "filter": nilIfEmpty(filter)}, []string{"project", "issues"}, limit)
	return items, wrapNotFound(err, "project "+projectID)
}

func (c *Client) CreateProject(input map[string]any) (*Project, error) {
	var out Project
	err := c.MutatePayload(`mutation($input: ProjectCreateInput!) { projectCreate(input: $input) { success project { `+projectDetailFields+` } } }`,
		map[string]any{"input": input}, "projectCreate", "project", &out)
	return &out, err
}

func (c *Client) UpdateProject(id string, input map[string]any) (*Project, error) {
	var out Project
	err := c.MutatePayload(`mutation($id: String!, $input: ProjectUpdateInput!) { projectUpdate(id: $id, input: $input) { success project { `+projectDetailFields+` } } }`,
		map[string]any{"id": id, "input": input}, "projectUpdate", "project", &out)
	return &out, err
}

func (c *Client) ArchiveProject(id string, archive bool) error {
	field := "projectArchive"
	if !archive {
		field = "projectUnarchive"
	}
	return c.MutatePayload(`mutation($id: String!) { `+field+`(id: $id) { success } }`, map[string]any{"id": id}, field, "", nil)
}

func (c *Client) DeleteProject(id string) error {
	err := c.MutatePayload(`mutation($id: String!) { projectDelete(id: $id) { success } }`, map[string]any{"id": id}, "projectDelete", "", nil)
	return wrapNotFound(err, "project "+id)
}

func (c *Client) ProjectStatuses() ([]ProjectStatus, error) {
	q := `query($first: Int, $after: String) { projectStatuses(first: $first, after: $after) { nodes { id name type } pageInfo { hasNextPage endCursor } } }`
	return Paginate[ProjectStatus](c, q, nil, []string{"projectStatuses"}, 0)
}

func (c *Client) Milestones(projectID string, limit int) ([]Milestone, error) {
	q := `query($id: String!, $first: Int, $after: String) { project(id: $id) { projectMilestones(first: $first, after: $after) {
  nodes { ` + milestoneFields + ` } pageInfo { hasNextPage endCursor } } } }`
	items, err := Paginate[Milestone](c, q, map[string]any{"id": projectID}, []string{"project", "projectMilestones"}, limit)
	return items, wrapNotFound(err, "project "+projectID)
}

func (c *Client) CreateMilestone(input map[string]any) (*Milestone, error) {
	var out Milestone
	err := c.MutatePayload(`mutation($input: ProjectMilestoneCreateInput!) { projectMilestoneCreate(input: $input) { success projectMilestone { `+milestoneFields+` } } }`,
		map[string]any{"input": input}, "projectMilestoneCreate", "projectMilestone", &out)
	return &out, err
}

func (c *Client) UpdateMilestone(id string, input map[string]any) (*Milestone, error) {
	var out Milestone
	err := c.MutatePayload(`mutation($id: String!, $input: ProjectMilestoneUpdateInput!) { projectMilestoneUpdate(id: $id, input: $input) { success projectMilestone { `+milestoneFields+` } } }`,
		map[string]any{"id": id, "input": input}, "projectMilestoneUpdate", "projectMilestone", &out)
	return &out, err
}

func (c *Client) DeleteMilestone(id string) error {
	return c.MutatePayload(`mutation($id: String!) { projectMilestoneDelete(id: $id) { success } }`, map[string]any{"id": id}, "projectMilestoneDelete", "", nil)
}

func (c *Client) ProjectUpdates(projectID string, limit int) ([]ProjectUpdate, error) {
	q := `query($id: String!, $first: Int, $after: String) { project(id: $id) { projectUpdates(first: $first, after: $after) {
  nodes { ` + projectUpdateFields + ` } pageInfo { hasNextPage endCursor } } } }`
	items, err := Paginate[ProjectUpdate](c, q, map[string]any{"id": projectID}, []string{"project", "projectUpdates"}, limit)
	return items, wrapNotFound(err, "project "+projectID)
}

func (c *Client) CreateProjectUpdate(input map[string]any) (*ProjectUpdate, error) {
	var out ProjectUpdate
	err := c.MutatePayload(`mutation($input: ProjectUpdateCreateInput!) { projectUpdateCreate(input: $input) { success projectUpdate { `+projectUpdateFields+` } } }`,
		map[string]any{"input": input}, "projectUpdateCreate", "projectUpdate", &out)
	return &out, err
}

func (c *Client) Documents(filter map[string]any, includeArchived bool, limit int) ([]Document, error) {
	q := `query($first: Int, $after: String, $filter: DocumentFilter, $arch: Boolean) {
  documents(first: $first, after: $after, filter: $filter, includeArchived: $arch) { nodes { ` + documentFields + ` } pageInfo { hasNextPage endCursor } } }`
	return Paginate[Document](c, q, map[string]any{"filter": nilIfEmpty(filter), "arch": includeArchived}, []string{"documents"}, limit)
}

func (c *Client) Document(id string) (*Document, error) {
	var out Document
	err := c.QueryField(`query($id: String!) { document(id: $id) { `+documentFields+` content } }`, map[string]any{"id": id}, "document", &out)
	if err != nil {
		return nil, wrapNotFound(err, "document "+id)
	}
	return &out, nil
}

func (c *Client) CreateDocument(input map[string]any) (*Document, error) {
	var out Document
	err := c.MutatePayload(`mutation($input: DocumentCreateInput!) { documentCreate(input: $input) { success document { `+documentFields+` content } } }`,
		map[string]any{"input": input}, "documentCreate", "document", &out)
	return &out, err
}

func (c *Client) UpdateDocument(id string, input map[string]any) (*Document, error) {
	var out Document
	err := c.MutatePayload(`mutation($id: String!, $input: DocumentUpdateInput!) { documentUpdate(id: $id, input: $input) { success document { `+documentFields+` content } } }`,
		map[string]any{"id": id, "input": input}, "documentUpdate", "document", &out)
	return &out, err
}

func (c *Client) DeleteDocument(id string) error {
	return c.MutatePayload(`mutation($id: String!) { documentDelete(id: $id) { success } }`, map[string]any{"id": id}, "documentDelete", "", nil)
}

func (c *Client) Initiatives(filter map[string]any, includeArchived bool, limit int) ([]Initiative, error) {
	q := `query($first: Int, $after: String, $filter: InitiativeFilter, $arch: Boolean) {
  initiatives(first: $first, after: $after, filter: $filter, includeArchived: $arch) { nodes { ` + initiativeFields + ` } pageInfo { hasNextPage endCursor } } }`
	return Paginate[Initiative](c, q, map[string]any{"filter": nilIfEmpty(filter), "arch": includeArchived}, []string{"initiatives"}, limit)
}

func (c *Client) Initiative(id string) (*Initiative, error) {
	var out Initiative
	err := c.QueryField(`query($id: String!) { initiative(id: $id) { `+initiativeFields+` content projects(first: 50) { nodes { id name } } } }`,
		map[string]any{"id": id}, "initiative", &out)
	if err != nil {
		return nil, wrapNotFound(err, "initiative "+id)
	}
	return &out, nil
}
