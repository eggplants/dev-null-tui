package api

import (
	"context"
	"net/http"
	"strings"
)

// Issue commands: a draft that starts with one opens a public GitHub issue on dev-null.sh, labelled bug or
// enhancement, in place of a commit.
const (
	IssueBug     = "/bug"
	IssueFeature = "/feature"
)

// MinIssueLength is the fewest characters an issue's text may have.
const MinIssueLength = 3

// IssueCommand splits a draft that starts with "/bug " or "/feature " into the command and the issue's text, or
// returns "" when it is a commit.
func IssueCommand(draft string) (command, text string) {
	for _, c := range []string{IssueBug, IssueFeature} {
		if rest, ok := strings.CutPrefix(draft, c); ok && (rest == "" || rest[0] == ' ' || rest[0] == '\n') {
			return c, strings.TrimSpace(rest)
		}
	}

	return "", draft
}

// IssueEnvironment is what the issue says about where it was written, in its collapsed Environment section, as far
// as a terminal knows it. Every field is optional and up to 100 characters.
type IssueEnvironment struct {
	Browser     string `json:"browser,omitempty"`
	OS          string `json:"os,omitempty"`
	Viewport    string `json:"viewport,omitempty"`
	PixelRatio  string `json:"pixel_ratio,omitempty"`
	Language    string `json:"language,omitempty"`
	ColorScheme string `json:"color_scheme,omitempty"`
	Page        string `json:"page,omitempty"`
}

// CreateIssue opens a feature request or a bug report, as the web's /feature and /bug do: the first "# Heading", or
// else the first line, is its title. Up to 10 open a day. When GitHub fails, the error's code is
// "github_issue_refused", safe to try again, or "github_issue_unanswered", when it may have been opened anyway.
func (c *Client) CreateIssue(ctx context.Context, command, text string, env IssueEnvironment) (*Issue, error) {
	in := map[string]any{"command": command, "body": text, "environment": env}

	var res Issue
	err := c.Do(ctx, http.MethodPost, "/api/v1/issues", in, &res)

	return &res, err
}
