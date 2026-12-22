package api

import (
	"encoding/json"
	"time"
)

// Profile types: an "@handle" is a user's or an organization's.
const (
	ProfileUser         = "user"
	ProfileOrganization = "organization"
)

// User is someone, or an organization where Type says so, as an author or in a list of people.
type User struct {
	Type           string    `json:"type"`
	ID             string    `json:"id"`
	Username       string    `json:"handle"`
	Name           string    `json:"name"`
	Bio            string    `json:"bio"`
	Company        string    `json:"company"`
	Location       string    `json:"location"`
	Website        string    `json:"website"`
	AvatarURL      string    `json:"avatar_url"`
	HTMLURL        string    `json:"html_url"`
	CreatedAt      time.Time `json:"created_at"`
	CommitsCount   *int      `json:"commits_count"`
	FollowersCount *int      `json:"followers_count"`
	FollowingCount *int      `json:"following_count"`
	// Lane is the user's color: a lane number from 0 to 5, or a custom "#rrggbb".
	Lane json.RawMessage `json:"lane"`
	// IsFollowed and FollowsYou say, in a list of people, how the signed-in user and this one follow each other.
	IsFollowed *bool `json:"is_followed"`
	FollowsYou *bool `json:"follows_you"`
	// Live is the stream they are live on, if they are.
	Live *Live `json:"live"`
	// FollowedByFollowingCount is how many of the people the user follows follow them, in suggestions.
	FollowedByFollowingCount *int `json:"followed_by_following_count"`
}

// Mention is where a commit's body mentions someone, counted in characters. Kind is ProfileUser or
// ProfileOrganization, and ID the id of the profile the mention captured, which still leads to them once they rename
// and someone else takes the handle; it is nil for a handle that was nobody's on /dev/null.
type Mention struct {
	Username string  `json:"handle"`
	Offset   int     `json:"offset"`
	Length   int     `json:"length"`
	Kind     string  `json:"kind"`
	ID       *string `json:"id"`
}

// Segment is a piece of a commit's body: "text", inline "code", or a fenced code "block" highlighted as HTML.
type Segment struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	Code     string `json:"code"`
	Language string `json:"language"`
	HTML     string `json:"html"`
}

type Image struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	// Description is the image's alt text, if its author gave it one.
	Description string `json:"description"`
}

type LinkPreview struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	SiteName    string `json:"site_name"`
	// IsPending is set while the card is still being made from the page.
	IsPending bool `json:"is_pending"`
}

type PollOption struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	VotesCount *int   `json:"votes_count"`
	Voted      bool   `json:"voted"`
	Percentage *int   `json:"percentage"`
}

type Poll struct {
	ID         string       `json:"id"`
	ClosesAt   *time.Time   `json:"closes_at"`
	IsClosed   bool         `json:"is_closed"`
	HasVoted   bool         `json:"has_voted"`
	TotalVotes *int         `json:"total_votes"`
	Options    []PollOption `json:"options"`
}

type Commit struct {
	ID              string        `json:"id"`
	ShortHash       string        `json:"short_hash"`
	Body            string        `json:"body"`
	BodySegments    []Segment     `json:"body_segments"`
	PreviewSegments []Segment     `json:"preview_segments"`
	Mentions        []Mention     `json:"mentions"`
	ParentID        *string       `json:"parent_id"`
	HTMLURL         string        `json:"html_url"`
	CreatedAt       time.Time     `json:"created_at"`
	DeletedAt       *time.Time    `json:"deleted_at"`
	Status          string        `json:"status"`
	StarsCount      int           `json:"stars_count"`
	RepliesCount    int           `json:"replies_count"`
	PasteisCount    int           `json:"pasteis_count"`
	Starred         bool          `json:"starred"`
	IsPinned        bool          `json:"is_pinned"`
	Author          *User         `json:"author"`
	Images          []Image       `json:"images"`
	LinkPreview     *LinkPreview  `json:"link_preview"`
	Poll            *Poll         `json:"poll"`
	QuotedCommitID  *string       `json:"quoted_commit_id"`
	QuotedCommit    *Commit       `json:"quoted_commit"`
	ReplyPreview    *Page[Commit] `json:"reply_preview"`
	// Guild is the guild whose board the commit was posted to, which keeps it out of profiles and the general logs.
	Guild *GuildBadge `json:"guild"`
	// JoinedGuild is, on the Following log, the handle of the joined guild that alone brought the commit there.
	JoinedGuild *string `json:"joined_guild"`
	// GuildMentions are the guilds the body's hashtags name, by their lowercase handle.
	GuildMentions GuildMentions `json:"guild_mentions"`

	// Translation is the body in the user's language, once they ask for it, shown in place of the body.
	Translation *Translation `json:"-"`
}

type Notification struct {
	ID          string     `json:"id"`
	Type        string     `json:"type"`
	SubjectID   string     `json:"subject_id"`
	Reason      *string    `json:"reason"`
	ReadAt      *time.Time `json:"read_at"`
	CreatedAt   time.Time  `json:"created_at"`
	Actor       *User      `json:"actor"`
	Actors      []User     `json:"actors"`
	GroupID     string     `json:"group_id"`
	EventCount  int        `json:"event_count"`
	ActorsCount int        `json:"actors_count"`
	UnreadCount int        `json:"unread_count"`
	Commit      *Commit    `json:"commit"`
	// Organization is the organization the notification is about, as a member hears about its commits and mentions
	// as its own.
	Organization *User `json:"organization"`
	// Timeout is the timeout a "timed_out" notification tells the user about.
	Timeout *Timeout `json:"timeout"`
}

// Timeout is a time the user can't post for, with the reason the moderators gave and its length in words, like
// "3 hours".
type Timeout struct {
	Reason   string    `json:"reason"`
	Duration string    `json:"duration"`
	EndsAt   time.Time `json:"ends_at"`
}

// Page is one page of a cursor-paginated list. NextCursor is empty on the last page.
type Page[T any] struct {
	Data       []T
	NextCursor string
}

func (p *Page[T]) UnmarshalJSON(data []byte) error {
	var raw struct {
		Data       []T     `json:"data"`
		NextCursor *string `json:"next_cursor"`
		Meta       struct {
			NextCursor *string `json:"next_cursor"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	p.Data = raw.Data
	switch {
	case raw.Meta.NextCursor != nil:
		p.NextCursor = *raw.Meta.NextCursor
	case raw.NextCursor != nil:
		p.NextCursor = *raw.NextCursor
	default:
		p.NextCursor = ""
	}

	return nil
}

// LogPage is a page of one of the three logs, with the people the API suggests when the Following log is empty.
// NewCommitsCount is only set when the page was asked for the commits since one.
type LogPage struct {
	Page[Commit]
	IsRanked        bool
	Suggestions     []User
	NewCommitsCount int
}

func (p *LogPage) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &p.Page); err != nil {
		return err
	}

	var raw struct {
		IsRanked        bool   `json:"is_ranked"`
		Suggestions     []User `json:"suggestions"`
		NewCommitsCount int    `json:"new_commits_count"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	p.IsRanked, p.Suggestions, p.NewCommitsCount = raw.IsRanked, raw.Suggestions, raw.NewCommitsCount

	return nil
}

// Thread is a commit as its page shows it, with the commits it replies to, oldest first, and the people besides its
// author a reply to it can go to.
type Thread struct {
	Commit            Commit
	Ancestors         []Commit
	ReplyParticipants []Participant
}

// Participant is someone a commit was addressed to.
type Participant struct {
	ID     string `json:"id"`
	Handle string `json:"handle"`
}

func (t *Thread) UnmarshalJSON(data []byte) error {
	var raw struct {
		Data              Commit        `json:"data"`
		Ancestors         []Commit      `json:"ancestors"`
		ReplyParticipants []Participant `json:"reply_participants"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	t.Commit, t.Ancestors, t.ReplyParticipants = raw.Data, raw.Ancestors, raw.ReplyParticipants

	return nil
}
