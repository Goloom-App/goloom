package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"git.f4mily.net/goloom/internal/agenttools"
	"git.f4mily.net/goloom/internal/domain"
	"git.f4mily.net/goloom/internal/security"
	"git.f4mily.net/goloom/internal/store/postgres"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestScheduleDraftInPlace(t *testing.T) {
	testScheduleDraftInPlace(t, newMCPFixture(t))
}

func TestPostgresScheduleDraftInPlace(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_URL")
	if dsn == "" {
		t.Skip("set TEST_POSTGRES_URL to run PostgreSQL integration tests")
	}
	enc, err := security.NewEncrypter("postgres-integration-test-secret-32b")
	if err != nil {
		t.Fatal(err)
	}
	s, err := postgres.New(t.Context(), dsn, enc)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	testScheduleDraftInPlace(t, seedMCPFixture(t, s))
}

func testScheduleDraftInPlace(t *testing.T, f mcpFixture) {
	t.Helper()
	ctx := t.Context()
	token, _, err := f.store.CreateUserAPIToken(ctx, f.user.ID, "scheduler", nil, `["read","write:schedule"]`, &f.team.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	var failAudit atomic.Bool
	useAudit := f.handler.deps.Audit
	f.handler.deps.Audit = func(ctx context.Context, event domain.AuditEvent) error {
		if failAudit.Load() {
			return errors.New("injected audit failure")
		}
		return useAudit(ctx, event)
	}
	srv := httptest.NewServer(f.handler)
	t.Cleanup(srv.Close)
	author := connectDraftMCP(t, srv.URL, f.apiToken(t, `["read","write"]`))
	scheduler := connectDraftMCP(t, srv.URL, token)

	draftResult := callDraftMCP(t, author, "draft_post", map[string]any{
		"team_id": f.team.ID, "title": "Title", "content": "Original",
		"target_accounts": []string{f.account.ID}, "visibility": "unlisted",
		"account_content_override": map[string]string{f.account.ID: "Platform version"},
	})
	var draft agenttools.DraftPostOutput
	decodeDraftMCP(t, draftResult, &draft)
	editResult := callDraftMCP(t, author, "modify_post", map[string]any{
		"team_id": f.team.ID, "post_id": draft.PostID, "content": "Reviewed body",
	})
	var edit agenttools.ModifyPostOutput
	decodeDraftMCP(t, editResult, &edit)
	if edit.PostID != draft.PostID || edit.Status != string(domain.PostStatusDraft) {
		t.Fatalf("edit did not update draft in place: %+v", edit)
	}

	before, err := f.store.GetScheduledPost(ctx, f.team.ID, draft.PostID)
	if err != nil {
		t.Fatal(err)
	}
	versionsBefore, err := f.store.ListPostVersionsForTeamPost(ctx, f.team.ID, draft.PostID)
	if err != nil || len(versionsBefore) != 1 || versionsBefore[0].Content != "Platform version" {
		t.Fatalf("prepared versions: %+v, %v", versionsBefore, err)
	}

	at := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
	args := map[string]any{
		"team_id": f.team.ID, "post_id": draft.PostID, "scheduled_at": at.Format(time.RFC3339),
	}
	failAudit.Store(true)
	args["title"], args["content"] = "Discarded title", "Discarded body"
	assertDraftMCPError(t, callDraftMCP(t, scheduler, "schedule_draft", args), "injected audit failure")
	failAudit.Store(false)

	args["scheduled_at"] = at.Add(-48 * time.Hour).Format(time.RFC3339)
	assertDraftMCPError(t, callDraftMCP(t, scheduler, "schedule_draft", args), "scheduled_at must be in the future")
	args["scheduled_at"] = at.Format(time.RFC3339)
	args["title"] = ""
	assertDraftMCPError(t, callDraftMCP(t, scheduler, "schedule_draft", args), "title")
	afterFailure, err := f.store.GetScheduledPost(ctx, f.team.ID, draft.PostID)
	if err != nil || !reflect.DeepEqual(before, afterFailure) {
		t.Fatalf("failed scheduling modified draft: %+v, %v", afterFailure, err)
	}

	result := callDraftMCP(t, scheduler, "schedule_draft", map[string]any{
		"team_id": f.team.ID, "post_id": draft.PostID, "scheduled_at": at.Format(time.RFC3339),
		"title": "Thursday title", "content": "Thursday broadcast",
	})
	var scheduled agenttools.SchedulePostOutput
	decodeDraftMCP(t, result, &scheduled)
	gotAt, err := time.Parse(time.RFC3339, scheduled.ScheduledAt)
	if err != nil || scheduled.PostID != draft.PostID || scheduled.Status != string(domain.PostStatusPending) || !gotAt.Equal(at) {
		t.Fatalf("unexpected schedule result: %+v", scheduled)
	}
	args["scheduled_at"] = at.Add(time.Hour).Format(time.RFC3339)
	assertDraftMCPError(t, callDraftMCP(t, scheduler, "schedule_draft", args), "post already left the review queue")
	postsResult := callDraftMCP(t, author, "get_posts", map[string]any{"team_id": f.team.ID})
	var posts agenttools.GetPostsOutput
	decodeDraftMCP(t, postsResult, &posts)
	if posts.Total != 1 {
		t.Fatalf("expected exactly one post, got %+v", posts)
	}
	after, err := f.store.GetScheduledPost(ctx, f.team.ID, draft.PostID)
	if err != nil {
		t.Fatal(err)
	}
	if !after.ScheduledAt.Equal(at) {
		t.Fatalf("unexpected stored schedule: %v", after.ScheduledAt)
	}
	before.Status, before.ScheduledAt, before.UpdatedAt = domain.PostStatusPending, after.ScheduledAt, after.UpdatedAt
	before.Title, before.Content = "Thursday title", "Thursday broadcast"
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("unexpected post changes\nwant %+v\ngot  %+v", before, after)
	}
	versionsAfter, err := f.store.ListPostVersionsForTeamPost(ctx, f.team.ID, draft.PostID)
	if err != nil || !reflect.DeepEqual(versionsBefore, versionsAfter) {
		t.Fatalf("version changed: %+v, %v", versionsAfter, err)
	}
	if err := f.store.MarkPostResult(ctx, draft.PostID, 1, domain.PostStatusPosted, "", nil); err != nil {
		t.Fatal(err)
	}
	assertDraftMCPError(t, callDraftMCP(t, scheduler, "schedule_draft", args), "post already left the review queue")
}

func connectDraftMCP(t *testing.T, endpoint, token string) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	client := mcp.NewClient(&mcp.Implementation{Name: "goloom-draft-test", Version: "0"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:   endpoint,
		HTTPClient: &http.Client{Transport: bearerRoundTripper{token: token, base: http.DefaultTransport}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

func callDraftMCP(t *testing.T, session *mcp.ClientSession, name string, arguments map[string]any) *mcp.CallToolResult {
	t.Helper()
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	return result
}

func assertDraftMCPError(t *testing.T, result *mcp.CallToolResult, want string) {
	t.Helper()
	if !result.IsError || !strings.Contains(draftMCPText(result), want) {
		t.Fatalf("expected tool error containing %q, got %q", want, draftMCPText(result))
	}
}

func draftMCPText(result *mcp.CallToolResult) string {
	for _, item := range result.Content {
		if item, ok := item.(*mcp.TextContent); ok {
			return item.Text
		}
	}
	return ""
}

func decodeDraftMCP(t *testing.T, result *mcp.CallToolResult, out any) {
	t.Helper()
	if result.IsError {
		t.Fatalf("tool error: %s", draftMCPText(result))
	}
	raw, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		t.Fatal(err)
	}
}

func TestScheduleDraftAuthorization(t *testing.T) {
	f := newMCPFixture(t)
	ctx := t.Context()
	other, err := f.store.CreateTeam(ctx, f.user.ID, domain.CreateTeamInput{Name: "other"})
	if err != nil {
		t.Fatal(err)
	}
	admin, err := f.store.UpsertOIDCUser(ctx, "seed-admin", "seed@mcp.test", "Seed")
	if err != nil {
		t.Fatal(err)
	}
	viewer, err := f.store.UpsertOIDCUser(ctx, "draft-viewer", "viewer@mcp.test", "Viewer")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.AddTeamMember(ctx, f.team.ID, domain.AddTeamMemberInput{UserID: viewer.ID, Role: domain.RoleViewer}); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(f.handler)
	t.Cleanup(srv.Close)
	author := connectDraftMCP(t, srv.URL, f.apiToken(t, `["read","write:draft"]`))
	var draft agenttools.DraftPostOutput
	decodeDraftMCP(t, callDraftMCP(t, author, "draft_post", map[string]any{
		"team_id": f.team.ID, "title": "Title", "content": "Body", "target_accounts": []string{f.account.ID},
	}), &draft)
	var foreign agenttools.DraftPostOutput
	decodeDraftMCP(t, callDraftMCP(t, author, "draft_post", map[string]any{
		"team_id": other.ID, "title": "Foreign title", "content": "Foreign body", "target_accounts": []string{},
	}), &foreign)

	for _, tc := range []struct {
		name, user, scopes, postID, want string
		boundTeam                        *string
	}{
		{name: "draft-only scope", user: f.user.ID, scopes: `["read","write:draft"]`, boundTeam: &f.team.ID, postID: draft.PostID, want: "write:schedule"},
		{name: "unbound token", user: f.user.ID, scopes: `["read","write:schedule"]`, postID: draft.PostID, want: "token bound"},
		{name: "token bound to another team", user: f.user.ID, scopes: `["read","write:schedule"]`, boundTeam: &other.ID, postID: draft.PostID, want: "token bound"},
		{name: "viewer", user: viewer.ID, scopes: `["read","write:schedule"]`, boundTeam: &f.team.ID, postID: draft.PostID, want: "forbidden"},
		{name: "admin without team role", user: admin.ID, scopes: `["read","write:schedule"]`, boundTeam: &f.team.ID, postID: draft.PostID, want: "forbidden"},
		{name: "foreign draft ID", user: f.user.ID, scopes: `["read","write:schedule"]`, boundTeam: &f.team.ID, postID: foreign.PostID, want: "not found"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token, _, err := f.store.CreateUserAPIToken(t.Context(), tc.user, "scheduler", nil, tc.scopes, tc.boundTeam, "")
			if err != nil {
				t.Fatal(err)
			}
			session := connectDraftMCP(t, srv.URL, token)
			result := callDraftMCP(t, session, "schedule_draft", map[string]any{
				"team_id": f.team.ID, "post_id": tc.postID, "scheduled_at": time.Now().Add(time.Hour).Format(time.RFC3339),
			})
			assertDraftMCPError(t, result, tc.want)
		})
	}
	post, err := f.store.GetScheduledPost(ctx, f.team.ID, draft.PostID)
	if err != nil || post.Status != domain.PostStatusDraft {
		t.Fatalf("unauthorized action altered draft: %+v, %v", post, err)
	}
}
