package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Guilds are public groups around a hashtag, with a bulletin board of the commits posted to them or carrying their
// hashtag. They are a preview the server shows only some users: to everyone else every guild call answers 404.

// GuildBadge is a guild as a commit names it: the board it was posted to, or one its hashtags stand for. IconURL is
// signed for the user, and nil for a guild without an icon, which shows its emoji.
type GuildBadge struct {
	Handle  string  `json:"handle"`
	Name    string  `json:"name"`
	Emoji   string  `json:"emoji"`
	IconURL *string `json:"icon_url"`
}

// GuildMentions are the guilds a text's hashtags name, by lowercase handle. The API sends an empty list rather than
// an empty object when there are none, which this reads as none.
type GuildMentions map[string]*GuildBadge

func (m *GuildMentions) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '[' {
		var list []json.RawMessage
		if err := json.Unmarshal(data, &list); err != nil {
			return err
		}
		*m = nil
		return nil
	}

	var guilds map[string]*GuildBadge
	if err := json.Unmarshal(data, &guilds); err != nil {
		return err
	}
	*m = guilds

	return nil
}

// Guild is a guild as the Guilds page lists it, with whether the user joined or muted it. A guild without a
// moderator is paused, and takes no new board posts until someone claims it.
type Guild struct {
	GuildBadge
	Description string `json:"description"`
	MemberCount int    `json:"member_count"`
	IsJoined    bool   `json:"is_joined"`
	IsMuted     bool   `json:"is_muted"`
	IsPaused    bool   `json:"is_paused"`
	HTMLURL     string `json:"html_url"`
}

// Guild limits, as the web has them.
const (
	MaxGuildNameLength        = 60
	MaxGuildDescriptionLength = 500
	MaxGuildReportLength      = 500
)

// NumberedPage is a page of a list numbered from 1, as the guild lists are. Next is 0 on the last page.
type NumberedPage[T any] struct {
	Data []T
	Next int
}

func (p *NumberedPage[T]) UnmarshalJSON(data []byte) error {
	var raw struct {
		Data  []T `json:"data"`
		Links struct {
			Next *string `json:"next"`
		} `json:"links"`
		Meta struct {
			CurrentPage int  `json:"current_page"`
			LastPage    *int `json:"last_page"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	p.Data, p.Next = raw.Data, 0
	// A board is a simple page, which doesn't count its pages, so only its link to the next one says there is one.
	more := raw.Links.Next != nil && *raw.Links.Next != ""
	if raw.Meta.LastPage != nil {
		more = raw.Meta.CurrentPage < *raw.Meta.LastPage
	}
	if more {
		p.Next = max(raw.Meta.CurrentPage, 1) + 1
	}

	return nil
}

func guildPath(handle string) string {
	return "/api/v1/guilds/" + url.PathEscape(handle)
}

func pageQuery(page int, query url.Values) string {
	if query == nil {
		query = url.Values{}
	}
	if page > 1 {
		query.Set("page", strconv.Itoa(page))
	}
	if len(query) == 0 {
		return ""
	}

	return "?" + query.Encode()
}

// Guilds lists guilds as the Guilds page does, by member count, 24 a page, or those whose name, handle or
// description has the words of q in it.
func (c *Client) Guilds(ctx context.Context, q string, page int) (*NumberedPage[Guild], error) {
	query := url.Values{}
	if q != "" {
		query.Set("q", q)
	}

	var res NumberedPage[Guild]
	err := c.Do(ctx, http.MethodGet, "/api/v1/guilds"+pageQuery(page, query), nil, &res)

	return &res, err
}

// GuildBoard is a page of a guild's board as its page shows it: the commits posted to it or carrying its hashtag,
// newest first, 30 a page, with the guild, the commit its moderator pinned and whether the user is that moderator.
// The pinned commit may also be one of the page's, which a board shows only once.
type GuildBoard struct {
	NumberedPage[Commit]
	Guild       Guild
	Pinned      *Commit
	CanModerate bool
}

func (b *GuildBoard) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &b.NumberedPage); err != nil {
		return err
	}

	var raw struct {
		Guild       Guild   `json:"guild"`
		Pinned      *Commit `json:"pinned_commit"`
		CanModerate bool    `json:"can_moderate"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	b.Guild, b.Pinned, b.CanModerate = raw.Guild, raw.Pinned, raw.CanModerate

	return nil
}

// GuildBoard reads a page of a guild's board.
func (c *Client) GuildBoard(ctx context.Context, handle string, page int) (*GuildBoard, error) {
	var res GuildBoard
	err := c.Do(ctx, http.MethodGet, guildPath(handle)+pageQuery(page, nil), nil, &res)

	return &res, err
}

// GuildMembers is a page of a guild's members: the moderator first, whose id ModeratorID is (nil while the guild is
// paused), then the newest joins, 50 a page, each with how they and the user follow each other.
type GuildMembers struct {
	NumberedPage[User]
	ModeratorID *string
}

func (m *GuildMembers) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &m.NumberedPage); err != nil {
		return err
	}

	var raw struct {
		ModeratorID *string `json:"moderator_id"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	m.ModeratorID = raw.ModeratorID

	return nil
}

func (c *Client) GuildMembers(ctx context.Context, handle string, page int) (*GuildMembers, error) {
	var res GuildMembers
	err := c.Do(ctx, http.MethodGet, guildPath(handle)+"/members"+pageQuery(page, nil), nil, &res)

	return &res, err
}

// JoinedGuild is a guild the user joined and didn't mute, with how many commits they missed on its board since
// ReadFrom: their last visit, or when they joined.
type JoinedGuild struct {
	GuildBadge
	MissedCommits int       `json:"missed_commits"`
	ReadFrom      time.Time `json:"read_from"`
	HTMLURL       string    `json:"html_url"`
}

// JoinedGuilds lists the guilds the user joined, as the web's left navigation does: the most missed commits first.
func (c *Client) JoinedGuilds(ctx context.Context) ([]JoinedGuild, error) {
	var res data[[]JoinedGuild]
	err := c.Do(ctx, http.MethodGet, "/api/v1/me/guilds", nil, &res)

	return res.Data, err
}

// ReadGuild clears the commits the user missed on a guild's board, as opening the board does on the web.
func (c *Client) ReadGuild(ctx context.Context, handle string) error {
	return c.Do(ctx, http.MethodPut, guildPath(handle)+"/read", nil, nil)
}

// JoinGuild joins a guild, which brings its board into the Following log and clears a mute of it, or leaves it.
func (c *Client) JoinGuild(ctx context.Context, handle string, join bool) error {
	return c.Do(ctx, toggle(join), guildPath(handle)+"/membership", nil, nil)
}

// MuteGuild hides a guild's commits from the logs and search, Following included, even while the user stays a
// member, or shows them again.
func (c *Client) MuteGuild(ctx context.Context, handle string, mute bool) error {
	return c.Do(ctx, toggle(mute), guildPath(handle)+"/mute", nil, nil)
}

// ReportGuild reports a guild the user doesn't moderate to the admins, privately. Reporting it again keeps the first
// report until an admin dismisses it.
func (c *Client) ReportGuild(ctx context.Context, handle, details string) error {
	return c.Do(ctx, http.MethodPost, guildPath(handle)+"/reports", map[string]string{"details": details}, nil)
}

// PinGuildCommit pins a top-level commit of its board as the guild's moderator, in place of the one pinned before,
// or unpins it.
func (c *Client) PinGuildCommit(ctx context.Context, handle, commitID string, pin bool) error {
	method := http.MethodPut
	if !pin {
		method = http.MethodDelete
	}

	return c.Do(ctx, method, guildPath(handle)+"/commits/"+url.PathEscape(commitID)+"/pin", nil, nil)
}

// NewGuild is a guild to create, or the edit of one. Its name must spell its hashtag, ignoring case, spaces and
// punctuation, as "Laravel 4ever" does #laravel4ever; Handle is left out to take it from the name. Emoji is one
// emoji.
type NewGuild struct {
	Handle      string `json:"handle,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Emoji       string `json:"emoji"`
	// RemoveIcon drops the icon of a guild being edited.
	RemoveIcon *bool `json:"remove_icon,omitempty"`
}

// GuildAnswer is the answer to creating or editing a guild: the guild as it is now, or, when the moderation flagged
// it, nil and the message saying it waits for an admin's review.
type GuildAnswer struct {
	Guild   *Guild `json:"data"`
	Message string `json:"message"`
}

// CreateGuild creates a guild, or claims a paused one, with the user as its moderator and first member, with icon as
// its icon if it isn't nil: a JPEG, PNG or WebP of up to 2 MB.
func (c *Client) CreateGuild(ctx context.Context, guild NewGuild, icon *File) (*GuildAnswer, error) {
	return c.saveGuild(ctx, http.MethodPost, "/api/v1/guilds", guild, icon)
}

// UpdateGuild edits the display name, description, emoji and icon of a guild the user moderates.
func (c *Client) UpdateGuild(ctx context.Context, handle string, guild NewGuild, icon *File) (*GuildAnswer, error) {
	guild.Handle = ""
	if guild.RemoveIcon == nil {
		keep := false
		guild.RemoveIcon = &keep
	}

	return c.saveGuild(ctx, http.MethodPut, guildPath(handle), guild, icon)
}

func (c *Client) saveGuild(ctx context.Context, method, path string, guild NewGuild, icon *File) (*GuildAnswer, error) {
	var res GuildAnswer
	var err error
	if icon == nil {
		err = c.Do(ctx, method, path, guild, &res)
	} else {
		err = c.DoFiles(ctx, method, path, guild, "images", []File{*icon}, &res)
	}

	return &res, err
}
