package client

const webhookFields = `id label url enabled resourceTypes allPublicTeams createdAt updatedAt team { id key name } creator { id name displayName email }`

const viewFields = `id name description shared slugId modelName createdAt updatedAt team { id key name } owner { id name displayName email }`

const notificationFields = `id type category createdAt readAt snoozedUntilAt archivedAt actor { id name displayName email }
... on IssueNotification { issue { id identifier title state { id name type } } comment { id body } }
... on ProjectNotification { project { id name } }`

func (c *Client) Webhooks(limit int) ([]Webhook, error) {
	q := `query($first: Int, $after: String) { webhooks(first: $first, after: $after) { nodes { ` + webhookFields + ` } pageInfo { hasNextPage endCursor } } }`
	return Paginate[Webhook](c, q, nil, []string{"webhooks"}, limit)
}

func (c *Client) Webhook(id string) (*Webhook, error) {
	var out Webhook
	err := c.QueryField(`query($id: String!) { webhook(id: $id) { `+webhookFields+` } }`, map[string]any{"id": id}, "webhook", &out)
	if err != nil {
		return nil, wrapNotFound(err, "webhook "+id)
	}
	return &out, nil
}

func (c *Client) CreateWebhook(input map[string]any) (*Webhook, error) {
	var out Webhook
	err := c.MutatePayload(`mutation($input: WebhookCreateInput!) { webhookCreate(input: $input) { success webhook { `+webhookFields+` secret } } }`,
		map[string]any{"input": input}, "webhookCreate", "webhook", &out)
	return &out, err
}

func (c *Client) UpdateWebhook(id string, input map[string]any) (*Webhook, error) {
	var out Webhook
	err := c.MutatePayload(`mutation($id: String!, $input: WebhookUpdateInput!) { webhookUpdate(id: $id, input: $input) { success webhook { `+webhookFields+` } } }`,
		map[string]any{"id": id, "input": input}, "webhookUpdate", "webhook", &out)
	return &out, err
}

func (c *Client) DeleteWebhook(id string) error {
	return c.MutatePayload(`mutation($id: String!) { webhookDelete(id: $id) { success } }`, map[string]any{"id": id}, "webhookDelete", "", nil)
}

func (c *Client) CustomViews(limit int) ([]CustomView, error) {
	q := `query($first: Int, $after: String) { customViews(first: $first, after: $after) { nodes { ` + viewFields + ` } pageInfo { hasNextPage endCursor } } }`
	return Paginate[CustomView](c, q, nil, []string{"customViews"}, limit)
}

func (c *Client) CustomView(id string) (*CustomView, error) {
	var out CustomView
	err := c.QueryField(`query($id: String!) { customView(id: $id) { `+viewFields+` filterData } }`, map[string]any{"id": id}, "customView", &out)
	if err != nil {
		return nil, wrapNotFound(err, "view "+id)
	}
	return &out, nil
}

func (c *Client) CustomViewIssues(id string, limit int) ([]Issue, error) {
	q := `query($id: String!, $first: Int, $after: String) { customView(id: $id) { issues(first: $first, after: $after) {
  nodes { ` + IssueFields + ` } pageInfo { hasNextPage endCursor } } } }`
	items, err := Paginate[Issue](c, q, map[string]any{"id": id}, []string{"customView", "issues"}, limit)
	return items, wrapNotFound(err, "view "+id)
}

func (c *Client) Notifications(includeArchived bool, limit int) ([]Notification, error) {
	q := `query($first: Int, $after: String, $arch: Boolean) { notifications(first: $first, after: $after, includeArchived: $arch) {
  nodes { ` + notificationFields + ` } pageInfo { hasNextPage endCursor } } }`
	return Paginate[Notification](c, q, map[string]any{"arch": includeArchived}, []string{"notifications"}, limit)
}

func (c *Client) UpdateNotification(id string, input map[string]any) error {
	return c.MutatePayload(`mutation($id: String!, $input: NotificationUpdateInput!) { notificationUpdate(id: $id, input: $input) { success } }`,
		map[string]any{"id": id, "input": input}, "notificationUpdate", "", nil)
}

func (c *Client) ArchiveNotification(id string) error {
	return c.MutatePayload(`mutation($id: String!) { notificationArchive(id: $id) { success } }`, map[string]any{"id": id}, "notificationArchive", "", nil)
}
