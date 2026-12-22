package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGuildMentionsReadAnEmptyListAsNone(t *testing.T) {
	var c Commit
	if err := json.Unmarshal([]byte(`{"id":"c1","guild_mentions":[]}`), &c); err != nil {
		t.Fatal(err)
	}
	if len(c.GuildMentions) != 0 {
		t.Errorf("guild mentions = %v, want none", c.GuildMentions)
	}

	if err := json.Unmarshal([]byte(`{"id":"c1","guild_mentions":{"rust":{"handle":"rust","name":"Rust","emoji":"🦀","icon_url":null}}}`), &c); err != nil {
		t.Fatal(err)
	}
	if g := c.GuildMentions["rust"]; g == nil || g.Name != "Rust" || g.Emoji != "🦀" {
		t.Errorf("guild mentions = %v, want #rust", c.GuildMentions)
	}
}

func TestGuildBoardReadsItsPagesAndPin(t *testing.T) {
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.RequestURI())
		_, _ = io.WriteString(w, `{
			"data": [{"id": "c1", "body": "#rust is fun", "guild_mentions": []}],
			"links": {"first": "/api/v1/guilds/rust?page=1", "prev": null, "next": "/api/v1/guilds/rust?page=2"},
			"meta": {"current_page": 1, "per_page": 30},
			"guild": {"handle": "rust", "name": "Rust", "emoji": "🦀", "member_count": 12, "is_joined": true},
			"pinned_commit": {"id": "c0", "body": "Welcome"},
			"can_moderate": true
		}`)
	}))
	defer srv.Close()

	board, err := New(srv.URL, nil).GuildBoard(context.Background(), "rust", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(board.Data) != 1 || board.Next != 2 {
		t.Errorf("board = %d commits, next %d; want 1, next 2", len(board.Data), board.Next)
	}
	if board.Guild.Handle != "rust" || board.Guild.MemberCount != 12 || !board.Guild.IsJoined {
		t.Errorf("guild = %+v", board.Guild)
	}
	if board.Pinned == nil || board.Pinned.ID != "c0" || !board.CanModerate {
		t.Errorf("pinned = %v, can moderate = %v", board.Pinned, board.CanModerate)
	}

	if _, err := New(srv.URL, nil).GuildBoard(context.Background(), "rust", 2); err != nil {
		t.Fatal(err)
	}
	if want := []string{"/api/v1/guilds/rust", "/api/v1/guilds/rust?page=2"}; len(asked) != 2 || asked[0] != want[0] || asked[1] != want[1] {
		t.Errorf("asked for %v, want %v", asked, want)
	}
}

func TestGuildAnswerTellsAReviewFromAGuild(t *testing.T) {
	status := http.StatusAccepted
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		if status == http.StatusAccepted {
			_, _ = io.WriteString(w, `{"message": "Your guild is waiting for review."}`)
			return
		}
		_, _ = io.WriteString(w, `{"data": {"handle": "rust", "name": "Rust"}}`)
	}))
	defer srv.Close()

	answer, err := New(srv.URL, nil).CreateGuild(context.Background(), NewGuild{Name: "Rust", Description: "Crabs", Emoji: "🦀"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if answer.Guild != nil || answer.Message == "" {
		t.Errorf("answer = %+v, want a message and no guild", answer)
	}

	status = http.StatusCreated
	answer, err = New(srv.URL, nil).CreateGuild(context.Background(), NewGuild{Name: "Rust", Description: "Crabs", Emoji: "🦀"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if answer.Guild == nil || answer.Guild.Handle != "rust" {
		t.Errorf("answer = %+v, want #rust", answer)
	}
}

func TestUpdateGuildSaysWhetherToKeepTheIcon(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = io.WriteString(w, `{"data": {"handle": "rust"}}`)
	}))
	defer srv.Close()

	if _, err := New(srv.URL, nil).UpdateGuild(context.Background(), "rust", NewGuild{Handle: "other", Name: "Rust", Description: "Crabs", Emoji: "🦀"}, nil); err != nil {
		t.Fatal(err)
	}
	if got["remove_icon"] != false {
		t.Errorf("remove_icon = %v, want false", got["remove_icon"])
	}
	if _, ok := got["handle"]; ok {
		t.Errorf("sent the handle %v, which an edit can't change", got["handle"])
	}
}

func TestIssueCommand(t *testing.T) {
	for _, tt := range []struct{ draft, command, text string }{
		{"/bug the log jumps", IssueBug, "the log jumps"},
		{"/feature\n# Dark mode\nplease", IssueFeature, "# Dark mode\nplease"},
		{"/bug", IssueBug, ""},
		{"/bugs are fun", "", "/bugs are fun"},
		{"fixed a /bug today", "", "fixed a /bug today"},
	} {
		command, text := IssueCommand(tt.draft)
		if command != tt.command || (command != "" && text != tt.text) {
			t.Errorf("IssueCommand(%q) = %q, %q; want %q, %q", tt.draft, command, text, tt.command, tt.text)
		}
	}
}

func TestMentionedProfileOpensTheCapturedID(t *testing.T) {
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path)
		_, _ = io.WriteString(w, `{"data": {"handle": "renamed"}}`)
	}))
	defer srv.Close()

	id := "0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b"
	client := New(srv.URL, nil)
	_, profile, err := client.MentionedProfile(context.Background(), Mention{Username: "old", Kind: ProfileUser, ID: &id})
	if err != nil || profile == nil || profile.Data.Username != "renamed" {
		t.Fatalf("profile = %v, %v", profile, err)
	}
	org, _, err := client.MentionedProfile(context.Background(), Mention{Username: "acme", Kind: ProfileOrganization, ID: &id})
	if err != nil || org == nil || org.Data.Type != ProfileOrganization {
		t.Fatalf("organization = %v, %v", org, err)
	}
	if want := []string{"/api/v1/mentions/" + id, "/api/v1/mentions/organizations/" + id}; len(asked) != 2 || asked[0] != want[0] || asked[1] != want[1] {
		t.Errorf("asked for %v, want %v", asked, want)
	}

	if _, _, err := client.MentionedProfile(context.Background(), Mention{Username: "nobody"}); err == nil {
		t.Error("found a mention of nobody")
	}
}

func TestNumberedPageSaysTheLastPage(t *testing.T) {
	for _, tc := range []struct {
		body string
		next int
	}{
		{`{"data": [], "links": {"next": null}, "meta": {"current_page": 2, "per_page": 30}}`, 0},
		{`{"data": [], "links": {"next": "/x?page=3"}, "meta": {"current_page": 2, "per_page": 30}}`, 3},
		{`{"data": [], "meta": {"current_page": 2, "last_page": 2}}`, 0},
		{`{"data": [], "meta": {"current_page": 1, "last_page": 4}}`, 2},
	} {
		var p NumberedPage[Guild]
		if err := json.Unmarshal([]byte(tc.body), &p); err != nil {
			t.Fatal(err)
		}
		if p.Next != tc.next {
			t.Errorf("%s: next %d, want %d", tc.body, p.Next, tc.next)
		}
	}
}
