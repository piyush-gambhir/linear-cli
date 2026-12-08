package client

const commentFields = `id body url createdAt updatedAt editedAt resolvedAt user { id name displayName email } issue { id identifier title } parent { id }`

func (c *Client) IssueComments(issueID string, limit int) ([]Comment, error) {
	q := `query($id: String!, $first: Int, $after: String) { issue(id: $id) { comments(first: $first, after: $after, orderBy: createdAt) {
  nodes { ` + commentFields + ` } pageInfo { hasNextPage endCursor } } } }`
	items, err := Paginate[Comment](c, q, map[string]any{"id": issueID}, []string{"issue", "comments"}, limit)
	return items, wrapNotFound(err, "issue "+issueID)
}

func (c *Client) Comment(id string) (*Comment, error) {
	var out Comment
	err := c.QueryField(`query($id: String!) { comment(id: $id) { `+commentFields+` } }`, map[string]any{"id": id}, "comment", &out)
	if err != nil {
		return nil, wrapNotFound(err, "comment "+id)
	}
	return &out, nil
}

func (c *Client) CreateComment(input map[string]any) (*Comment, error) {
	var out Comment
	err := c.MutatePayload(`mutation($input: CommentCreateInput!) { commentCreate(input: $input) { success comment { `+commentFields+` } } }`,
		map[string]any{"input": input}, "commentCreate", "comment", &out)
	return &out, err
}

func (c *Client) UpdateComment(id, body string) (*Comment, error) {
	var out Comment
	err := c.MutatePayload(`mutation($id: String!, $input: CommentUpdateInput!) { commentUpdate(id: $id, input: $input) { success comment { `+commentFields+` } } }`,
		map[string]any{"id": id, "input": map[string]any{"body": body}}, "commentUpdate", "comment", &out)
	return &out, err
}

func (c *Client) DeleteComment(id string) error {
	return c.MutatePayload(`mutation($id: String!) { commentDelete(id: $id) { success } }`, map[string]any{"id": id}, "commentDelete", "", nil)
}

func (c *Client) ResolveComment(id string, resolve bool) (*Comment, error) {
	field := "commentResolve"
	if !resolve {
		field = "commentUnresolve"
	}
	var out Comment
	err := c.MutatePayload(`mutation($id: String!) { `+field+`(id: $id) { success comment { `+commentFields+` } } }`,
		map[string]any{"id": id}, field, "comment", &out)
	return &out, err
}
