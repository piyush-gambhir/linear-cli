package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
)

type noAuth struct{}

func (noAuth) Apply(*http.Request) error { return nil }
func (noAuth) Describe() string          { return "none" }

// recordingServer answers every request with a GraphQL error so client calls
// return quickly, and records each query document it receives.
func recordingServer(t *testing.T) (*Client, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var queries []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query string `json:"query"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		queries = append(queries, body.Query)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":null,"errors":[{"message":"recorded"}]}`))
	}))
	t.Cleanup(srv.Close)
	c := New(noAuth{}, srv.URL, false)
	return c, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), queries...)
	}
}

func TestEveryDocumentValidatesAgainstLinearSchema(t *testing.T) {
	sdl, err := os.ReadFile("testdata/linear-schema.graphql")
	if err != nil {
		t.Fatal(err)
	}
	schema, gqlErr := gqlparser.LoadSchema(&ast.Source{Name: "linear", Input: string(sdl)})
	if gqlErr != nil {
		t.Fatalf("loading schema: %v", gqlErr)
	}

	c, recorded := recordingServer(t)
	m := map[string]any{}
	calls := []func(){
		func() { _, _ = c.Issue("X-1") },
		func() { _, _ = c.IssueByBranch("b") },
		func() { _, _ = c.Issues(IssueListOptions{Limit: 1}) },
		func() { _, _ = c.SearchIssues(IssueSearchOptions{Term: "x", Limit: 1}) },
		func() { _, _ = c.CreateIssue(m) },
		func() { _, _ = c.UpdateIssue("x", m) },
		func() { _ = c.DeleteIssue("x", false) },
		func() { _ = c.ArchiveIssue("x") },
		func() { _ = c.UnarchiveIssue("x") },
		func() { _ = c.SubscribeIssue("x", "", true) },
		func() { _ = c.SubscribeIssue("x", "u", false) },
		func() { _, _ = c.CreateRelation("a", "b", "blocks") },
		func() { _ = c.DeleteRelation("x") },
		func() { _, _ = c.IssueAttachments("x") },
		func() { _, _ = c.LinkURL("x", "https://e", "t") },
		func() { _, _ = c.CreateAttachment(m) },
		func() { _ = c.DeleteAttachment("x") },
		func() { _, _ = c.RequestUpload("text/plain", "a.txt", 1) },
		func() { _, _ = c.IssueComments("x", 1) },
		func() { _, _ = c.Comment("x") },
		func() { _, _ = c.CreateComment(m) },
		func() { _, _ = c.UpdateComment("x", "b") },
		func() { _ = c.DeleteComment("x") },
		func() { _, _ = c.ResolveComment("x", true) },
		func() { _, _ = c.ResolveComment("x", false) },
		func() { _, _ = c.Viewer() },
		func() { _, _ = c.Organization() },
		func() { _, _ = c.RateLimit() },
		func() { _, _ = c.Users(nil, false, 1) },
		func() { _, _ = c.User("x") },
		func() { _, _ = c.Teams(nil, false, 1) },
		func() { _, _ = c.Team("x") },
		func() { _, _ = c.TeamMembers("x", 1) },
		func() { _, _ = c.WorkflowStates(nil, 1) },
		func() { _, _ = c.Labels(nil, false, 1) },
		func() { _, _ = c.CreateLabel(m) },
		func() { _, _ = c.UpdateLabel("x", m) },
		func() { _ = c.DeleteLabel("x") },
		func() { _, _ = c.Cycles(nil, false, 1) },
		func() { _, _ = c.Cycle("x") },
		func() { _, _ = c.Projects(nil, "", false, 1) },
		func() { _, _ = c.Project("x") },
		func() { _, _ = c.ProjectIssues("x", nil, 1) },
		func() { _, _ = c.CreateProject(m) },
		func() { _, _ = c.UpdateProject("x", m) },
		func() { _ = c.ArchiveProject("x", true) },
		func() { _ = c.ArchiveProject("x", false) },
		func() { _ = c.DeleteProject("x") },
		func() { _, _ = c.ProjectStatuses() },
		func() { _, _ = c.Milestones("x", 1) },
		func() { _, _ = c.CreateMilestone(m) },
		func() { _, _ = c.UpdateMilestone("x", m) },
		func() { _ = c.DeleteMilestone("x") },
		func() { _, _ = c.ProjectUpdates("x", 1) },
		func() { _, _ = c.CreateProjectUpdate(m) },
		func() { _, _ = c.Documents(nil, false, 1) },
		func() { _, _ = c.Document("x") },
		func() { _, _ = c.CreateDocument(m) },
		func() { _, _ = c.UpdateDocument("x", m) },
		func() { _ = c.DeleteDocument("x") },
		func() { _, _ = c.Initiatives(nil, false, 1) },
		func() { _, _ = c.Initiative("x") },
		func() { _, _ = c.Webhooks(1) },
		func() { _, _ = c.Webhook("x") },
		func() { _, _ = c.CreateWebhook(m) },
		func() { _, _ = c.UpdateWebhook("x", m) },
		func() { _ = c.DeleteWebhook("x") },
		func() { _, _ = c.CustomViews(1) },
		func() { _, _ = c.CustomView("x") },
		func() { _, _ = c.CustomViewIssues("x", 1) },
		func() { _, _ = c.Notifications(false, 1) },
		func() { _ = c.UpdateNotification("x", m) },
		func() { _ = c.ArchiveNotification("x") },
	}
	for _, call := range calls {
		call()
	}
	docs := recorded()
	if len(docs) != len(calls) {
		t.Fatalf("recorded %d documents for %d calls", len(docs), len(calls))
	}
	for _, doc := range docs {
		if _, errs := gqlparser.LoadQueryWithRules(schema, doc, nil); errs != nil {
			t.Errorf("invalid document: %v\n%s", errs, doc)
		}
	}
}
