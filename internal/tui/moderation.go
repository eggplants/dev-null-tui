package tui

import (
	"context"
	"fmt"
	"time"

	"github.com/rivo/tview"

	"github.com/eggplants/dev-null-tui/internal/api"
)

// moderationEntry is a timeout or a ban the user got.
type moderationEntry struct {
	ban      bool
	reason   string
	duration string
	from     time.Time
	until    time.Time
}

// moderationView lists the user's own timeouts and bans, newest first, as their profile shows them on the web.
type moderationView struct {
	*pager[*moderationEntry]
}

func newModerationHistory(app *App) *moderationView {
	m := &moderationView{}
	m.pager = newPager(app, "Moderation history", emptyState("no timeouts or bans", "Nothing the moderators did is on your record."), moderationLines)
	m.end = ""
	m.load = func(ctx context.Context, _ string) ([]*moderationEntry, string, error) {
		history, err := app.client.ModerationHistory(ctx)
		if err != nil {
			return nil, "", err
		}

		return moderationEntries(history), "", nil
	}

	return m
}

// moderationEntries puts the timeouts and bans together, newest first.
func moderationEntries(h *api.ModerationHistory) []*moderationEntry {
	var entries []*moderationEntry
	for _, t := range h.Timeouts {
		entries = append(entries, &moderationEntry{reason: t.Reason, duration: t.Duration, from: t.StartedAt, until: t.EndsAt})
	}
	for _, b := range h.Bans {
		entries = append(entries, &moderationEntry{ban: true, reason: b.Reason, from: b.BannedAt})
	}
	for i := 1; i < len(entries); i++ {
		for j := i; j > 0 && entries[j].from.After(entries[j-1].from); j-- {
			entries[j], entries[j-1] = entries[j-1], entries[j]
		}
	}

	return entries
}

func moderationLines(e *moderationEntry, selected bool, width int) []string {
	bar := " "
	if selected {
		bar = fmt.Sprintf("[%s]▌[-]", colorPrimary)
	}

	var head, facts string
	if e.ban {
		head = fmt.Sprintf("[%s]✕[-] [%s::b]Banned[-::-]", colorDanger, colorInk)
		facts = fmt.Sprintf("[%s]%s[-]", colorMuted, e.from.Local().Format("Jan 2, 2006 15:04"))
	} else {
		head = fmt.Sprintf("[%s]⧗[-] [%s::b]Timeout[-::-] [%s]· %s[-]", colorWarning, colorInk, colorMuted, tview.Escape(e.duration))
		if e.until.After(now()) {
			head += " " + pill("now", colorWarning)
		}
		facts = fmt.Sprintf("[%s]%s → %s[-]", colorMuted, e.from.Local().Format("Jan 2, 2006 15:04"), e.until.Local().Format("Jan 2, 2006 15:04"))
	}

	lines := wrap(head, bar+" ", width)
	lines = append(lines, wrap(fmt.Sprintf("[%s]Reason: [%s]%s[-]", colorMuted, colorInk, tview.Escape(e.reason)), bar+"   ", width)...)
	lines = append(lines, wrap(facts, bar+"   ", width)...)

	return append(lines, "")
}

func (m *moderationView) Hints() []hint {
	return []hint{{"j/k", "move"}, {"R", "refresh"}}
}
