package client

const IssueFields = `id identifier number title priority priorityLabel estimate dueDate url branchName
createdAt updatedAt startedAt completedAt canceledAt archivedAt
state { id name type color } team { id key name } assignee { id name displayName email }
project { id name } cycle { id number name } labels(first: 20) { nodes { id name color } }
parent { id identifier title }`

const IssueDetailFields = IssueFields + `
description trashed creator { id name displayName email } projectMilestone { id name }
children(first: 50) { nodes { id identifier title state { id name type } } }
relations(first: 50) { nodes { id type relatedIssue { id identifier title state { id name type } } } }
inverseRelations(first: 50) { nodes { id type issue { id identifier title state { id name type } } } }
attachments(first: 50) { nodes { id title subtitle url createdAt } }
subscribers(first: 50) { nodes { id name displayName email } }`

func (c *Client) Issue(id string) (*Issue, error) {
	var out Issue
	err := c.QueryField(`query($id: String!) { issue(id: $id) { `+IssueDetailFields+` } }`, map[string]any{"id": id}, "issue", &out)
	if err != nil {
		return nil, wrapNotFound(err, "issue "+id)
	}
	return &out, nil
}

func (c *Client) IssueByBranch(branch string) (*Issue, error) {
	var out Issue
	err := c.QueryField(`query($b: String!) { issueVcsBranchSearch(branchName: $b) { `+IssueDetailFields+` } }`, map[string]any{"b": branch}, "issueVcsBranchSearch", &out)
	if err != nil {
		return nil, wrapNotFound(err, "issue for branch "+branch)
	}
	return &out, nil
}

type IssueListOptions struct {
	Filter          map[string]any
	OrderBy         string
	IncludeArchived bool
	Limit           int
}

func (c *Client) Issues(o IssueListOptions) ([]Issue, error) {
	q := `query($first: Int, $after: String, $filter: IssueFilter, $orderBy: PaginationOrderBy, $arch: Boolean) {
  issues(first: $first, after: $after, filter: $filter, orderBy: $orderBy, includeArchived: $arch) {
    nodes { ` + IssueFields + ` } pageInfo { hasNextPage endCursor } } }`
	return Paginate[Issue](c, q, map[string]any{"filter": nilIfEmpty(o.Filter), "orderBy": orderBy(o.OrderBy), "arch": o.IncludeArchived}, []string{"issues"}, o.Limit)
}

type IssueSearchOptions struct {
	Term            string
	Filter          map[string]any
	TeamID          string
	IncludeComments bool
	IncludeArchived bool
	Limit           int
}

func (c *Client) SearchIssues(o IssueSearchOptions) ([]Issue, error) {
	q := `query($first: Int, $after: String, $term: String!, $filter: IssueFilter, $team: String, $comments: Boolean, $arch: Boolean) {
  searchIssues(first: $first, after: $after, term: $term, filter: $filter, teamId: $team, includeComments: $comments, includeArchived: $arch) {
    nodes { ` + IssueFields + ` } pageInfo { hasNextPage endCursor } } }`
	vars := map[string]any{"term": o.Term, "filter": nilIfEmpty(o.Filter), "comments": o.IncludeComments, "arch": o.IncludeArchived}
	if o.TeamID != "" {
		vars["team"] = o.TeamID
	}
	return Paginate[Issue](c, q, vars, []string{"searchIssues"}, o.Limit)
}

func (c *Client) CreateIssue(input map[string]any) (*Issue, error) {
	var out Issue
	err := c.MutatePayload(`mutation($input: IssueCreateInput!) { issueCreate(input: $input) { success issue { `+IssueDetailFields+` } } }`,
		map[string]any{"input": input}, "issueCreate", "issue", &out)
	return &out, err
}

func (c *Client) UpdateIssue(id string, input map[string]any) (*Issue, error) {
	var out Issue
	err := c.MutatePayload(`mutation($id: String!, $input: IssueUpdateInput!) { issueUpdate(id: $id, input: $input) { success issue { `+IssueDetailFields+` } } }`,
		map[string]any{"id": id, "input": input}, "issueUpdate", "issue", &out)
	return &out, err
}

func (c *Client) DeleteIssue(id string, permanent bool) error {
	return c.MutatePayload(`mutation($id: String!, $p: Boolean) { issueDelete(id: $id, permanentlyDelete: $p) { success } }`,
		map[string]any{"id": id, "p": permanent}, "issueDelete", "", nil)
}

func (c *Client) ArchiveIssue(id string) error {
	return c.MutatePayload(`mutation($id: String!) { issueArchive(id: $id) { success } }`, map[string]any{"id": id}, "issueArchive", "", nil)
}

func (c *Client) UnarchiveIssue(id string) error {
	return c.MutatePayload(`mutation($id: String!) { issueUnarchive(id: $id) { success } }`, map[string]any{"id": id}, "issueUnarchive", "", nil)
}

func (c *Client) SubscribeIssue(id, userID string, subscribe bool) error {
	field := "issueSubscribe"
	if !subscribe {
		field = "issueUnsubscribe"
	}
	vars := map[string]any{"id": id}
	if userID != "" {
		vars["user"] = userID
	}
	return c.MutatePayload(`mutation($id: String!, $user: String) { `+field+`(id: $id, userId: $user) { success } }`, vars, field, "", nil)
}

func (c *Client) CreateRelation(issueID, relatedID, relType string) (*Relation, error) {
	var out Relation
	err := c.MutatePayload(`mutation($input: IssueRelationCreateInput!) { issueRelationCreate(input: $input) { success issueRelation { id type issue { id identifier title } relatedIssue { id identifier title } } } }`,
		map[string]any{"input": map[string]any{"issueId": issueID, "relatedIssueId": relatedID, "type": relType}}, "issueRelationCreate", "issueRelation", &out)
	return &out, err
}

func (c *Client) DeleteRelation(id string) error {
	return c.MutatePayload(`mutation($id: String!) { issueRelationDelete(id: $id) { success } }`, map[string]any{"id": id}, "issueRelationDelete", "", nil)
}

func (c *Client) IssueAttachments(issueID string) ([]Attachment, error) {
	q := `query($id: String!, $first: Int, $after: String) { issue(id: $id) { attachments(first: $first, after: $after) {
  nodes { id title subtitle url source createdAt creator { id name displayName email } } pageInfo { hasNextPage endCursor } } } }`
	items, err := Paginate[Attachment](c, q, map[string]any{"id": issueID}, []string{"issue", "attachments"}, 0)
	return items, wrapNotFound(err, "issue "+issueID)
}

func (c *Client) LinkURL(issueID, url, title string) (*Attachment, error) {
	var out Attachment
	vars := map[string]any{"issue": issueID, "url": url}
	if title != "" {
		vars["title"] = title
	}
	err := c.MutatePayload(`mutation($issue: String!, $url: String!, $title: String) { attachmentLinkURL(issueId: $issue, url: $url, title: $title) { success attachment { id title subtitle url createdAt } } }`,
		vars, "attachmentLinkURL", "attachment", &out)
	return &out, err
}

func (c *Client) CreateAttachment(input map[string]any) (*Attachment, error) {
	var out Attachment
	err := c.MutatePayload(`mutation($input: AttachmentCreateInput!) { attachmentCreate(input: $input) { success attachment { id title subtitle url createdAt } } }`,
		map[string]any{"input": input}, "attachmentCreate", "attachment", &out)
	return &out, err
}

func (c *Client) DeleteAttachment(id string) error {
	return c.MutatePayload(`mutation($id: String!) { attachmentDelete(id: $id) { success } }`, map[string]any{"id": id}, "attachmentDelete", "", nil)
}

type UploadFile struct {
	UploadURL   string `json:"uploadUrl"`
	AssetURL    string `json:"assetUrl"`
	ContentType string `json:"contentType"`
	Filename    string `json:"filename"`
	Size        int    `json:"size"`
	Headers     []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	} `json:"headers"`
}

func (c *Client) RequestUpload(contentType, filename string, size int) (*UploadFile, error) {
	var out UploadFile
	err := c.MutatePayload(`mutation($ct: String!, $fn: String!, $size: Int!) { fileUpload(contentType: $ct, filename: $fn, size: $size) { success uploadFile { uploadUrl assetUrl contentType filename size headers { key value } } } }`,
		map[string]any{"ct": contentType, "fn": filename, "size": size}, "fileUpload", "uploadFile", &out)
	return &out, err
}

// UploadFile requests a signed URL from Linear, PUTs the bytes, and returns the asset URL.
func (c *Client) UploadFile(contentType, filename string, data []byte) (string, error) {
	up, err := c.RequestUpload(contentType, filename, len(data))
	if err != nil {
		return "", err
	}
	headers := map[string]string{}
	for _, h := range up.Headers {
		headers[h.Key] = h.Value
	}
	if err := c.PutFile(up.UploadURL, headers, contentType, data); err != nil {
		return "", err
	}
	return up.AssetURL, nil
}

func nilIfEmpty(m map[string]any) any {
	if len(m) == 0 {
		return nil
	}
	return m
}

func orderBy(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func wrapNotFound(err error, what string) error {
	if err == nil {
		return nil
	}
	if apiErr, ok := err.(*APIError); ok && apiErr.IsNotFound() {
		return &NotFoundError{What: what}
	}
	if _, ok := err.(*NotFoundError); ok {
		return &NotFoundError{What: what}
	}
	return err
}
