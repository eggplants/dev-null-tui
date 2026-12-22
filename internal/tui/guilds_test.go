package tui

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/eggplants/dev-null-tui/internal/api"
)

// mentionID is the id the mention of @old captured, which is @renamed's now.
const mentionID = "0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b"

// guildAPI has a guild, #rust, which the user joined, hot topics, a timeout, and an organization the user is a
// member of. With noGuilds, it answers every guild call 404, as for a user guilds aren't available to.
type guildAPI struct {
	mu       sync.Mutex
	noGuilds bool
	// issueFails is the error code opening an issue answers with, if it fails.
	issueFails string
	// asked are the calls that change something, as "METHOD path".
	asked     []string
	commits   []api.NewCommit
	scheduled []api.NewScheduledCommit
	issues    []map[string]any
}

func (f *guildAPI) did(call string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	return slices.Contains(f.asked, call)
}

func (f *guildAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	me := map[string]any{"id": "u0", "handle": "me", "name": "Me", "lane": 1, "organizations": []any{
		map[string]any{"type": "organization", "id": "o1", "handle": "acme", "name": "Acme", "role": "member"},
	}}
	alice := map[string]any{"id": "u1", "handle": "alice", "name": "Alice", "lane": 2}
	rust := map[string]any{"handle": "rust", "name": "Rust", "emoji": "🦀", "icon_url": nil}
	at := time.Now().Add(-time.Hour).Format(time.RFC3339)
	page := func(data ...any) map[string]any {
		return map[string]any{"data": data, "meta": map[string]any{"next_cursor": nil}}
	}
	numbered := func(data ...any) map[string]any {
		return map[string]any{"data": data, "meta": map[string]any{"current_page": 1, "last_page": 1}}
	}

	route := r.Method + " " + r.URL.Path
	if f.noGuilds && (strings.Contains(r.URL.Path, "/guilds")) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": "Not Found"})
		return
	}

	var out any
	switch route {
	case "GET /api/v1/me":
		out = map[string]any{"data": me}
	case "GET /api/v1/log/following":
		out = page(
			map[string]any{
				"id": "c1", "short_hash": "aaa1111", "body": "learning #rust today", "status": "approved", "created_at": at, "author": alice,
				"joined_guild": "rust", "guild_mentions": map[string]any{"rust": rust},
			},
			map[string]any{
				"id": "c2", "short_hash": "bbb2222", "body": "thanks @old", "status": "approved", "created_at": at, "author": alice,
				"guild_mentions": []any{}, "mentions": []any{map[string]any{"handle": "old", "offset": 7, "length": 4, "kind": "user", "id": mentionID}},
			},
		)
	case "GET /api/v1/me/guilds":
		out = map[string]any{"data": []any{map[string]any{"handle": "rust", "name": "Rust", "emoji": "🦀", "missed_commits": 3, "read_from": at}}}
	case "GET /api/v1/guilds":
		out = numbered(map[string]any{"handle": "rust", "name": "Rust", "emoji": "🦀", "description": "Fearless concurrency", "member_count": 12, "is_joined": true},
			map[string]any{"handle": "go", "name": "Go", "emoji": "🐹", "description": "Gophers", "member_count": 40})
	case "GET /api/v1/guilds/rust":
		out = map[string]any{
			"data": []any{
				map[string]any{"id": "b0", "short_hash": "ccc0000", "body": "Welcome to #rust", "status": "approved", "created_at": at, "author": alice, "guild": rust},
				map[string]any{"id": "b1", "short_hash": "ccc1111", "body": "borrowck won again", "status": "approved", "created_at": at, "author": alice, "guild": rust},
			},
			"meta":          map[string]any{"current_page": 1, "last_page": 1},
			"guild":         map[string]any{"handle": "rust", "name": "Rust", "emoji": "🦀", "description": "Fearless concurrency", "member_count": 12, "is_joined": true},
			"pinned_commit": map[string]any{"id": "b0", "short_hash": "ccc0000", "body": "Welcome to #rust", "status": "approved", "created_at": at, "author": alice, "guild": rust},
			"can_moderate":  false,
		}
	case "GET /api/v1/guilds/rust/members":
		out = map[string]any{"data": []any{alice}, "meta": map[string]any{"current_page": 1, "last_page": 1}, "moderator_id": "u1"}
	case "PUT /api/v1/guilds/rust/read", "POST /api/v1/guilds/rust/membership", "DELETE /api/v1/guilds/rust/membership", "POST /api/v1/guilds/rust/mute":
		f.asked = append(f.asked, route)
		w.WriteHeader(http.StatusNoContent)
		return
	case "POST /api/v1/commits":
		var in api.NewCommit
		_ = json.NewDecoder(r.Body).Decode(&in)
		f.commits = append(f.commits, in)
		w.WriteHeader(http.StatusCreated)
		out = map[string]any{"data": map[string]any{"id": "c9", "short_hash": "9999999", "body": in.Body, "status": "approved", "author": me}}
	case "POST /api/v1/scheduled-commits":
		var in api.NewScheduledCommit
		_ = json.NewDecoder(r.Body).Decode(&in)
		f.scheduled = append(f.scheduled, in)
		w.WriteHeader(http.StatusCreated)
		out = map[string]any{"data": map[string]any{"id": "s1", "body": in.Body, "scheduled_at": in.ScheduledAt, "status": "scheduled"}}
	case "POST /api/v1/issues":
		if f.issueFails != "" {
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]any{"code": f.issueFails, "message": "GitHub did not create the issue."})
			return
		}
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		f.issues = append(f.issues, in)
		w.WriteHeader(http.StatusCreated)
		out = map[string]any{"number": 1234, "url": "https://github.com/dev-null-sh/dev-null.sh/issues/1234"}
	case "GET /api/v1/headlines":
		out = map[string]any{"data": []any{map[string]any{"id": "h1", "name": "Go 1.27 is out", "summary": "Everyone tried the new iterators."}}}
	case "GET /api/v1/headlines/h1":
		out = map[string]any{
			"data":    []any{map[string]any{"id": "t1", "short_hash": "ddd1111", "body": "range over func, finally", "status": "approved", "created_at": at, "author": alice}},
			"name":    "Go 1.27 is out",
			"summary": "Everyone tried the new iterators.",
		}
	case "GET /api/v1/notifications":
		out = page(map[string]any{
			"id": "n1", "type": "timed_out", "created_at": at, "actors_count": 0, "unread_count": 1,
			"timeout": map[string]any{"reason": "Spam or self-promotion", "duration": "3 hours", "ends_at": time.Now().Add(2 * time.Hour).Format(time.RFC3339)},
		})
	case "GET /api/v1/me/moderation-history":
		out = map[string]any{"data": map[string]any{
			"timeouts_count": 1, "bans_count": 0, "bans": []any{},
			"timeouts": []any{map[string]any{"id": "t1", "reason": "Spam or self-promotion", "duration": "3 hours", "started_at": at, "ends_at": time.Now().Add(2 * time.Hour).Format(time.RFC3339)}},
		}}
	case "GET /api/v1/mentions/" + mentionID:
		out = map[string]any{"data": map[string]any{"id": "u7", "handle": "renamed", "name": "Renamed"}}
	case "GET /api/v1/users/renamed":
		out = map[string]any{"data": map[string]any{"id": "u7", "handle": "renamed", "name": "Renamed", "bio": "I took a new handle."}}
	default:
		out = page()
	}

	_ = json.NewEncoder(w).Encode(out)
}

func TestSaysWhichJoinedGuildBroughtACommit(t *testing.T) {
	h := start(t, &guildAPI{})
	h.waitFor("learning #rust today")
	h.waitFor("#rust · because you joined")
}

func TestReadsAGuildBoardAndPostsToIt(t *testing.T) {
	f := &guildAPI{}
	h := start(t, f)
	h.waitFor("aaa1111")

	h.typeText("gu")
	h.waitFor("$ ls /dev/guilds")
	h.waitFor("✓ joined · 3 new")
	h.key(tcell.KeyEnter)
	h.waitFor("Fearless concurrency")
	h.waitFor("◇ Pinned to board")
	h.waitFor("borrowck won again")
	h.waitUntil(func(string) bool { return f.did("PUT /api/v1/guilds/rust/read") }, "the board marked read")
	// The pinned commit shows once, above the others.
	if n := strings.Count(h.text(), "Welcome to #rust"); n != 1 {
		t.Errorf("the pinned commit shows %d times", n)
	}

	h.typeText("c")
	h.waitFor("New commit · #rust board")
	h.typeText("shipped a crate")
	h.key(tcell.KeyCtrlS)
	h.waitFor("shipped a crate · on #rust")

	// A commit for later goes to the board too.
	h.typeText("c")
	h.waitFor("New commit · #rust board")
	h.typeText("release notes")
	h.key(tcell.KeyCtrlT)
	h.waitFor("Commit it later")
	h.typeText("+2h")
	h.key(tcell.KeyEnter)
	h.waitFor("◷ goes out")
	h.key(tcell.KeyCtrlS)
	h.waitFor("Scheduled for")

	h.typeText("J")
	h.waitUntil(func(string) bool { return f.did("DELETE /api/v1/guilds/rust/membership") }, "the guild left")

	h.typeText("e")
	h.waitFor("#rust members")
	h.waitFor("moderator")

	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.commits) != 1 || f.commits[0].GuildHandle != "rust" {
		t.Errorf("sent %+v", f.commits)
	}
	if len(f.scheduled) != 1 || f.scheduled[0].GuildHandle != "rust" {
		t.Errorf("scheduled %+v", f.scheduled)
	}
}

func TestSaysWhenGuildsArentAvailable(t *testing.T) {
	h := start(t, &guildAPI{noGuilds: true})
	h.waitFor("aaa1111")

	h.typeText("gu")
	h.waitFor("guilds aren't available to you yet")
	if strings.Contains(h.text(), "fatal: not found") {
		t.Error("said guilds' 404 as an error")
	}
}

func TestReadsHotTopics(t *testing.T) {
	h := start(t, &guildAPI{})
	h.waitFor("aaa1111")

	h.typeText("gt")
	h.waitFor("Go 1.27 is out")
	h.waitFor("Everyone tried the new iterators.")
	h.key(tcell.KeyEnter)
	h.waitFor("range over func, finally")
}

func TestOpensAnIssueFromADraft(t *testing.T) {
	f := &guildAPI{}
	h := start(t, f)
	h.waitFor("aaa1111")

	h.typeText("c")
	h.waitFor("New commit")
	h.typeText("/bug the log jumps")
	h.waitFor("opens a public bug report on GitHub")
	h.key(tcell.KeyCtrlS)
	h.waitFor("Open a public bug report")
	h.key(tcell.KeyRight)
	h.key(tcell.KeyEnter)
	h.waitFor("Opened #1234")

	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.issues) != 1 || f.issues[0]["command"] != "/bug" || f.issues[0]["body"] != "the log jumps" {
		t.Errorf("sent %+v", f.issues)
	}
	if len(f.commits) != 0 {
		t.Errorf("committed %+v as well", f.commits)
	}
}

func TestShowsATimeoutAndTheModerationHistory(t *testing.T) {
	h := start(t, &guildAPI{})
	h.waitFor("aaa1111")

	h.typeText("4")
	h.waitFor("You were put in timeout")
	h.waitFor("Reason: Spam or self-promotion · Duration: 3 hours")
	h.waitFor("Posting resumes")
	h.key(tcell.KeyEnter)
	h.waitFor("Moderation history")
	h.waitFor("Timeout · 3 hours")
}

func TestOpensAMentionByTheProfileItCaptured(t *testing.T) {
	h := start(t, &guildAPI{})
	h.waitFor("bbb2222")

	h.typeText("j@")
	h.waitFor("I took a new handle.")
}

func TestPostsAsOneOfTheUsersOrganizations(t *testing.T) {
	f := &guildAPI{}
	h := start(t, f)
	h.waitFor("aaa1111")

	h.typeText("c")
	h.waitFor("New commit")
	h.typeText("we shipped")
	h.screen.InjectKey(tcell.KeyRune, 'a', tcell.ModAlt)
	h.waitFor("@acme; empty posts as you")
	h.typeText("@other")
	h.key(tcell.KeyEnter)
	h.waitFor("You aren't a member of @other")

	h.screen.InjectKey(tcell.KeyRune, 'a', tcell.ModAlt)
	h.waitFor("Post as")
	h.typeText("@ac")
	h.key(tcell.KeyDown)
	h.key(tcell.KeyEnter)
	h.waitFor("New commit · as @acme")
	h.key(tcell.KeyCtrlS)
	h.waitFor("we shipped · as @acme")

	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.commits) != 1 || f.commits[0].Author != "acme" {
		t.Errorf("sent %+v", f.commits)
	}
}

func TestKeepsTheIssueDraftWhenGitHubRefusesIt(t *testing.T) {
	h := start(t, &guildAPI{issueFails: "github_issue_refused"})
	h.waitFor("aaa1111")

	h.typeText("c")
	h.waitFor("New commit")
	h.typeText("/feature dark mode")
	h.key(tcell.KeyCtrlS)
	h.waitFor("request on GitHub as you?")
	h.key(tcell.KeyRight)
	h.key(tcell.KeyEnter)
	h.waitFor("GitHub didn't open the feature request")
	// The composer is still open with the draft, and ^s tries again.
	h.waitFor("/feature dark mode")
	h.key(tcell.KeyCtrlS)
	h.waitFor("request on GitHub as you?")
}
