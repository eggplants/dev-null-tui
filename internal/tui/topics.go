package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/eggplants/dev-null-tui/internal/api"
)

// topicsView lists the hot topics the web's aside has, each with its recap; ⏎ opens one's commits.
type topicsView struct {
	*pager[*api.Headline]
}

func newHotTopics(app *App) *topicsView {
	t := &topicsView{}
	t.pager = newPager(app, "Hot topics", emptyState("nothing is hot right now", "R asks again."), topicLines)
	t.end = ""
	t.load = func(ctx context.Context, _ string) ([]*api.Headline, string, error) {
		headlines, err := app.client.Headlines(ctx)

		return pointers(headlines), "", err
	}
	// The aside lists the first of them too.
	t.afterReload = func() {
		headlines := make([]api.Headline, len(t.items))
		for i, h := range t.items {
			headlines[i] = *h
		}
		app.headlines = headlines
	}
	t.onActivate = func() {
		if h, ok := t.Selected(); ok {
			app.push(newHeadline(app, *h))
		}
	}

	return t
}

func topicLines(h *api.Headline, selected bool, width int) []string {
	bar := " "
	if selected {
		bar = fmt.Sprintf("[%s]▌[-]", colorPrimary)
	}

	lines := wrap(fmt.Sprintf("[%s]▲[-] [%s::b]%s[-::-]", colorWarning, colorInk, tview.Escape(h.Name)), bar+" ", width)
	if h.Summary != nil && *h.Summary != "" {
		summary := wrap(fmt.Sprintf("[%s]%s[-]", colorMuted, tview.Escape(*h.Summary)), bar+"   ", width)
		lines = append(lines, truncateLines(summary, 3)...)
	}

	return append(lines, "")
}

func (t *topicsView) Hints() []hint {
	hints := []hint{{"j/k", "move"}}
	if _, ok := t.Selected(); ok {
		hints = append(hints, hint{"⏎", "open"})
	}

	return append(hints, hint{"R", "refresh"})
}

func (t *topicsView) InputHandler() func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
	list := t.listView.InputHandler()

	return func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
		if h, ok := t.Selected(); ok && (event.Key() == tcell.KeyEnter || event.Key() == tcell.KeyRune && event.Rune() == 'l') {
			t.app.push(newHeadline(t.app, *h))
			return
		}
		list(event, setFocus)
	}
}

// newHeadline is a hot topic's page: its commits from the past week under its recap.
func newHeadline(app *App, h api.Headline) *commitFeed {
	// latest is the page as it last came, which the load leaves for afterReload to take in on the UI goroutine.
	var latest *api.HeadlinePage
	f := newCommitFeed(app, h.Name, emptyState("no commits on this topic any more"), func(ctx context.Context, _ string) ([]*api.Commit, string, error) {
		page, err := app.client.Headline(ctx, h.ID)
		if err != nil {
			return nil, "", err
		}
		latest = page

		return pointers(page.Commits), "", nil
	})
	f.afterReload = func() {
		if latest == nil {
			return
		}
		if latest.Name != "" {
			h.Name = latest.Name
		}
		if latest.Summary != nil {
			h.Summary = latest.Summary
		}
		f.title = h.Name
		f.Invalidate()
	}
	f.header = func(width int) []string {
		lines := wrap(fmt.Sprintf("[%s]▲[-] [%s::b]%s[-::-]", colorWarning, colorInk, tview.Escape(h.Name)), " ", width)
		if h.Summary != nil && *h.Summary != "" {
			lines = append(lines, "")
			for _, p := range strings.Split(*h.Summary, "\n") {
				lines = append(lines, wrap(fmt.Sprintf("[%s]%s[-]", colorMuted, tview.Escape(p)), " ", width)...)
			}
		}

		return append(lines, fmt.Sprintf("[%s]%s[-]", theme.hairline, strings.Repeat("─", max(width, 0))))
	}

	return f
}
