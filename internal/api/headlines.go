package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// Headline is one of the hot topics the web's aside lists, with the recap of it, once there is one.
type Headline struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Summary *string `json:"summary"`
}

// Headlines lists the hot topics.
func (c *Client) Headlines(ctx context.Context) ([]Headline, error) {
	var res data[[]Headline]
	err := c.Do(ctx, http.MethodGet, "/api/v1/headlines", nil, &res)

	return res.Data, err
}

// HeadlinePage is a hot topic's page: its commits from the past week, with its name and recap.
type HeadlinePage struct {
	Commits []Commit
	Name    string
	Summary *string
}

func (p *HeadlinePage) UnmarshalJSON(data []byte) error {
	var raw struct {
		Data    []Commit `json:"data"`
		Name    string   `json:"name"`
		Summary *string  `json:"summary"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	p.Commits, p.Name, p.Summary = raw.Data, raw.Name, raw.Summary

	return nil
}

func (c *Client) Headline(ctx context.Context, id string) (*HeadlinePage, error) {
	var res HeadlinePage
	err := c.Do(ctx, http.MethodGet, "/api/v1/headlines/"+url.PathEscape(id), nil, &res)

	return &res, err
}
