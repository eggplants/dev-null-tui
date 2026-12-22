package tui

import (
	"context"
	"fmt"
	"time"

	"github.com/rivo/tview"

	"github.com/eggplants/dev-null-tui/internal/api"
)

// asideEvery is how often the aside asks again who to follow and who is live.
const asideEvery = 10 * time.Minute

// refreshAside asks who to follow and which of the people the user follows are live, for the aside.
func (a *App) refreshAside() {
	var suggested, live []api.User
	a.async(func(ctx context.Context) error {
		var err error
		if suggested, err = a.client.SuggestedUsers(ctx, 0); err != nil {
			return err
		}
		live, err = a.client.LiveFollowing(ctx)
		return err
	}, func(err error) {
		// The aside only adds to the screen, so it goes without them until the next try.
		if err != nil {
			return
		}
		a.suggested, a.liveNow = suggested, live
	})

	var headlines []api.Headline
	a.async(func(ctx context.Context) (err error) {
		headlines, err = a.client.Headlines(ctx)
		return err
	}, func(err error) {
		if err == nil {
			a.headlines = headlines
		}
	})
	a.refreshJoinedGuilds()
}

// refreshJoinedGuilds asks which guilds the user joined and how many commits they missed in each, unless guilds
// aren't available to them, which the first 404 says.
func (a *App) refreshJoinedGuilds() {
	if a.guildsOff {
		return
	}

	var joined []api.JoinedGuild
	a.async(func(ctx context.Context) (err error) {
		joined, err = a.client.JoinedGuilds(ctx)
		return err
	}, func(err error) {
		switch {
		case isNotFound(err):
			a.guildsOff, a.joinedGuilds = true, nil
		case err == nil:
			a.joinedGuilds = joined
		}
	})
}

// asideDiscoverLines are who to follow and who is live, for the aside, as the web's aside has them.
func (a *App) asideDiscoverLines(width int) []string {
	var lines []string
	if len(a.liveNow) > 0 {
		lines = append(lines, fmt.Sprintf("[%s::b]Live now[-::-]", colorInk))
		for i := range a.liveNow {
			u := &a.liveNow[i]
			lines = append(lines, fmt.Sprintf(" [%s]●[-] [%s]@%s[-]", colorDanger, laneColor(u), tview.Escape(firstLine(u.Username, width-4))))
		}
		lines = append(lines, "")
	}
	if len(a.suggested) > 0 {
		lines = append(lines, fmt.Sprintf("[%s::b]$ who --should-follow[-::-]", colorInk))
		for i := range a.suggested[:min(3, len(a.suggested))] {
			u := &a.suggested[i]
			lines = append(lines, fmt.Sprintf(" [%s]●[-] [%s]@%s[-]", laneColor(u), colorMuted, tview.Escape(firstLine(u.Username, width-4))))
		}
		lines = append(lines, fmt.Sprintf(" [%s]g w for more[-]", colorFaint), "")
	}
	if len(a.joinedGuilds) > 0 {
		lines = append(lines, fmt.Sprintf("[%s::b]Guilds[-::-]", colorInk))
		for _, g := range a.joinedGuilds[:min(5, len(a.joinedGuilds))] {
			missed := ""
			if g.MissedCommits > 0 {
				missed = fmt.Sprintf(" [%s]%s[-]", colorPrimary, missedCount(g.MissedCommits))
			}
			lines = append(lines, fmt.Sprintf(" %s [%s]#%s[-]%s", guildMark(g.GuildBadge), colorMuted, tview.Escape(firstLine(g.Handle, width-10)), missed))
		}
		lines = append(lines, fmt.Sprintf(" [%s]g u for all[-]", colorFaint), "")
	}
	if len(a.headlines) > 0 {
		lines = append(lines, fmt.Sprintf("[%s::b]Hot topics[-::-]", colorInk))
		for _, h := range a.headlines[:min(3, len(a.headlines))] {
			lines = append(lines, fmt.Sprintf(" [%s]▲[-] [%s]%s[-]", colorWarning, colorMuted, tview.Escape(firstLine(h.Name, width-4))))
		}
		lines = append(lines, fmt.Sprintf(" [%s]g t for more[-]", colorFaint), "")
	}

	return lines
}

// newWhoToFollow lists the people the web suggests following, with why: f follows one, x says not interested and R
// suggests others.
func newWhoToFollow(app *App) *peopleList {
	round := 0
	l := newPeopleList(app, "Who to follow", emptyState("nobody to suggest right now", "R asks again."),
		func(ctx context.Context, _ string) ([]*api.User, string, error) {
			people, err := app.client.SuggestedUsers(ctx, round)
			return pointers(people), "", err
		})
	l.alsoFollow = true
	l.undo = &peopleAction{
		key: 'x', label: "not interested", done: "You won't see @%s suggested again.",
		do: func(ctx context.Context, u string) error { return app.client.DismissSuggestion(ctx, u) },
	}
	l.extraHints = func() []hint { return []hint{{"R", "others"}} }
	reload := l.pager.Reload
	// R asks for others; the first load is the first round.
	l.reload = func() {
		if l.loaded {
			round++
		}
		reload()
	}

	return l
}
