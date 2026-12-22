package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/eggplants/dev-null-tui/internal/api"
)

// Guilds are public groups around a hashtag, each with a bulletin board, which the server shows only some users for
// now. For the others every guild call answers 404, which the views say in words rather than as an error.

// guildsUnavailable is what a guild view says when the server doesn't show the user guilds.
var guildsUnavailable = []string{"guilds aren't available to you yet", "They are a preview on /dev/null for now."}

// missedCount is how many commits were missed on a board, as the web's navigation counts them.
func missedCount(n int) string {
	if n > 99 {
		return "99+"
	}

	return strconv.Itoa(n)
}

// guildMark is the guild's emoji, which the web shows where it has no icon.
func guildMark(g api.GuildBadge) string {
	if g.Emoji == "" {
		return fmt.Sprintf("[%s]#[-]", colorPrimary)
	}

	return tview.Escape(g.Emoji)
}

// guildLabel is a guild as a commit names it: its emoji and hashtag.
func guildLabel(g api.GuildBadge) string {
	return fmt.Sprintf("%s [%s]#%s[-]", guildMark(g), colorPrimary, tview.Escape(g.Handle))
}

// guildLine says which guild a commit belongs to: the board it was posted to, and on the Following log the joined
// guild that alone brought it there, as the web's "because you joined" does. It is "" for any other commit.
func guildLine(c *api.Commit, full bool) string {
	var badge *api.GuildBadge
	posted := c.Guild != nil
	switch {
	case posted:
		badge = c.Guild
	case c.JoinedGuild != nil:
		badge = c.GuildMentions[strings.ToLower(*c.JoinedGuild)]
		if badge == nil {
			badge = &api.GuildBadge{Handle: *c.JoinedGuild}
		}
	default:
		return ""
	}

	line := guildLabel(*badge)
	if posted {
		line = fmt.Sprintf("[%s]on the board of[-] %s", colorMuted, line)
	}
	if c.JoinedGuild != nil {
		line += fmt.Sprintf(" [%s]· because you joined[-]", colorMuted)
	}
	if posted && full {
		line += fmt.Sprintf(" [%s]· not shown in general logs[-]", colorFaint)
	}

	return line
}

// guildList is a list of guilds: ⏎ opens one's board, J joins or leaves it and M mutes it.
type guildList struct {
	*pager[*api.Guild]

	// keys handles the keys the owner adds, returning nil for those it used, and extraHints names them.
	keys       func(event *tcell.EventKey) *tcell.EventKey
	extraHints func() []hint
	// after runs once the first page is in, after the list took in whether guilds are available.
	after func()
	// unavailable is set by a load the server answered 404, as it does when guilds aren't available to the user.
	unavailable atomic.Bool
}

func newGuildList(app *App, title string, empty []string, load func(ctx context.Context, cursor string) ([]*api.Guild, string, error)) *guildList {
	l := &guildList{}
	l.pager = newPager(app, title, empty, func(g *api.Guild, selected bool, width int) []string {
		return guildLines(app, g, selected, width)
	})
	l.end = ""
	l.load = func(ctx context.Context, cursor string) ([]*api.Guild, string, error) {
		guilds, next, err := load(ctx, cursor)
		l.unavailable.Store(isNotFound(err))
		if isNotFound(err) {
			return nil, "", nil
		}

		return guilds, next, err
	}
	l.afterReload = func() {
		if l.unavailable.Load() {
			app.guildsOff, app.joinedGuilds = true, nil
			l.empty = emptyState(guildsUnavailable[0], guildsUnavailable[1])
			l.SetFooter(l.empty...)
		}
		if l.after != nil {
			l.after()
		}
	}
	l.onActivate = func() {
		if g, ok := l.Selected(); ok {
			app.push(newGuildBoard(app, g.Handle))
		}
	}

	return l
}

func guildLines(app *App, g *api.Guild, selected bool, width int) []string {
	bar := " "
	if selected {
		bar = fmt.Sprintf("[%s]▌[-]", colorPrimary)
	}

	var pills []string
	if g.IsPaused {
		pills = append(pills, pill("paused", colorWarning))
	}
	if g.IsMuted {
		pills = append(pills, pill("muted", colorMuted))
	}
	if g.IsJoined {
		joined := "✓ joined"
		if n := app.missed(g.Handle); n > 0 {
			joined += " · " + missedCount(n) + " new"
		}
		pills = append(pills, pill(joined, colorPrimary))
	}

	head := fmt.Sprintf("%s [%s::b]%s[-::-] [%s]#%s[-]", guildMark(g.GuildBadge), colorInk, tview.Escape(g.Name), colorPrimary, tview.Escape(g.Handle))
	lines := []string{spread(bar+" "+head, strings.Join(pills, " "), width)}
	if g.Description != "" {
		lines = append(lines, truncateLines(wrap(fmt.Sprintf("[%s]%s[-]", colorMuted, tview.Escape(g.Description)), bar+"   ", width), 2)...)
	}
	if g.MemberCount > 0 || g.HTMLURL != "" {
		lines = append(lines, bar+"   "+fmt.Sprintf("[%s]%s member%s[-]", colorFaint, count(g.MemberCount), plural(g.MemberCount)))
	}

	return append(lines, "")
}

// missed is how many commits the user missed on a guild's board, as the aside last heard.
func (a *App) missed(handle string) int {
	for _, g := range a.joinedGuilds {
		if strings.EqualFold(g.Handle, handle) {
			return g.MissedCommits
		}
	}

	return 0
}

func (l *guildList) Hints() []hint {
	hints := []hint{{"j/k", "move"}}
	if g, ok := l.Selected(); ok {
		hints = append(hints, hint{"⏎", "board"})
		if g.IsJoined {
			hints = append(hints, hint{"J", "leave"})
		} else {
			hints = append(hints, hint{"J", "join"})
		}
		if g.IsMuted {
			hints = append(hints, hint{"M", "unmute"})
		} else {
			hints = append(hints, hint{"M", "mute"})
		}
	}
	if l.extraHints != nil {
		hints = append(hints, l.extraHints()...)
	}

	return hints
}

func (l *guildList) InputHandler() func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
	list := l.listView.InputHandler()

	return func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
		if l.keys != nil {
			if event = l.keys(event); event == nil {
				return
			}
		}

		g, ok := l.Selected()
		switch {
		case !ok || event.Key() != tcell.KeyRune && event.Key() != tcell.KeyEnter:
		case event.Key() == tcell.KeyEnter || event.Rune() == 'l':
			l.app.push(newGuildBoard(l.app, g.Handle))
			return
		case event.Rune() == 'J':
			l.app.joinGuild(g, func() { l.Invalidate() })
			return
		case event.Rune() == 'M':
			l.app.muteGuild(g, func() { l.Invalidate() })
			return
		}

		list(event, setFocus)
	}
}

// newGuilds lists the guilds the user joined, with the commits they missed on each board, and all of them, as the
// web's Guilds page does: f searches them, n creates one.
func newGuilds(app *App) *tabbedView {
	t := newTabbedView(app, "Guilds")
	// query is what the guilds are searched for, which the loads read off the UI goroutine.
	query := &inboxFilter{}
	t.head = func(width int) []string {
		ls := fmt.Sprintf(" [%s::b]$ ls /dev/guilds[-::-]", colorPrimary)
		if q := query.get(); q != "" {
			ls += fmt.Sprintf(" [%s]| grep %s[-]", colorInk, tview.Escape(firstLine(q, max(width-30, 10))))
		}
		return []string{ls, ""}
	}

	joined := newGuildList(app, "Guilds", emptyState("you haven't joined a guild yet", "T lists them all, where J joins one."),
		func(ctx context.Context, _ string) ([]*api.Guild, string, error) {
			guilds, err := app.client.JoinedGuilds(ctx)
			if err != nil {
				return nil, "", err
			}
			out := make([]*api.Guild, len(guilds))
			for i, g := range guilds {
				out[i] = &api.Guild{GuildBadge: g.GuildBadge, IsJoined: true, HTMLURL: g.HTMLURL}
			}
			return out, "", nil
		})
	joined.after = func() {
		// The missed counts the list shows are the aside's.
		app.refreshJoinedGuilds()
	}

	var all *guildList
	all = newGuildList(app, "Guilds", emptyState("no guilds here", "n creates one."),
		func(ctx context.Context, cursor string) ([]*api.Guild, string, error) {
			page := 1
			if cursor != "" {
				page, _ = strconv.Atoi(cursor)
			}
			res, err := app.client.Guilds(ctx, query.get(), page)
			if err != nil {
				return nil, "", err
			}
			next := ""
			if res.Next > 0 {
				next = strconv.Itoa(res.Next)
			}
			return pointers(res.Data), next, nil
		})

	for _, l := range []*guildList{joined, all} {
		l.header = t.header
		l.headerOverlay = t.overlayHead
		l.keys = t.tabKeys
		l.extraHints = t.tabHints
	}
	t.add("Joined", joined)
	t.add("All", all)
	t.keys = func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() != tcell.KeyRune {
			return event
		}
		switch event.Rune() {
		case 'f':
			input := app.askLine("Search guilds", "words of a name, #handle or description", query.get(), nil)
			input.done = func(text string) {
				query.set(strings.TrimSpace(text))
				t.switchTab(1)
				all.Reload()
			}
		case 'F':
			if query.get() == "" {
				return event
			}
			query.set("")
			t.switchTab(1)
			all.Reload()
		case 'n':
			app.editGuild(nil, func(g *api.Guild) { app.push(newGuildBoard(app, g.Handle)) })
		default:
			return event
		}
		return nil
	}
	t.hints = func() []hint {
		hints := []hint{{"f", "search"}}
		if query.get() != "" {
			hints = append(hints, hint{"F", "all"})
		}
		return append(hints, hint{"n", "new guild"})
	}

	return t
}

// joinGuild joins a guild or leaves it, as its Join button does: joining brings its board into Following and clears a
// mute of it.
func (a *App) joinGuild(g *api.Guild, done func()) {
	join := !g.IsJoined
	a.act(func(ctx context.Context) error {
		return a.client.JoinGuild(ctx, g.Handle, join)
	}, func(err error) {
		if err != nil {
			a.flashError(err)
			return
		}
		g.IsJoined = join
		if join {
			g.IsMuted = false
			g.MemberCount++
			a.succeed("Joined #%s. Its board's commits come into Following.", tview.Escape(g.Handle))
		} else {
			g.MemberCount = max(g.MemberCount-1, 0)
			a.succeed("Left #%s. M mutes it, to keep its commits out of the logs too.", tview.Escape(g.Handle))
		}
		a.refreshJoinedGuilds()
		done()
	})
}

// muteGuild mutes a guild, which keeps its commits out of the logs and search even while the user is a member, or
// unmutes it.
func (a *App) muteGuild(g *api.Guild, done func()) {
	mute := !g.IsMuted
	a.act(func(ctx context.Context) error {
		return a.client.MuteGuild(ctx, g.Handle, mute)
	}, func(err error) {
		if err != nil {
			a.flashError(err)
			return
		}
		g.IsMuted = mute
		if mute {
			a.succeed("Muted #%s: its commits stay out of your logs and search.", tview.Escape(g.Handle))
		} else {
			a.succeed("Unmuted #%s.", tview.Escape(g.Handle))
		}
		a.refreshJoinedGuilds()
		done()
	})
}

// reportGuild reports a guild's name, description or icon to the admins, privately.
func (a *App) reportGuild(g *api.Guild) {
	input := a.askLine("Report #"+g.Handle, "what's wrong with it, for the admins; only they see it", "", nil)
	input.done = func(text string) {
		details := strings.TrimSpace(text)
		switch {
		case details == "":
			a.flash("Say what's wrong with #%s to report it.", tview.Escape(g.Handle))
			return
		case utf8.RuneCountInString(details) > api.MaxGuildReportLength:
			a.fail("A report is up to %d characters.", api.MaxGuildReportLength)
			return
		}
		a.act(func(ctx context.Context) error {
			return a.client.ReportGuild(ctx, g.Handle, details)
		}, func(err error) {
			if err != nil {
				a.flashError(err)
				return
			}
			a.succeed("Reported #%s. Thanks, the admins will look at it.", tview.Escape(g.Handle))
		})
	}
}

// editGuild creates a guild, when g is nil, or edits the display name, description and emoji of one the user
// moderates, asking for each in turn, as the web's form has them. The icon is the web's to change.
func (a *App) editGuild(g *api.Guild, done func(g *api.Guild)) {
	var draft api.NewGuild
	if g != nil {
		draft = api.NewGuild{Name: g.Name, Description: g.Description, Emoji: g.Emoji}
	}

	nameHelp := "its hashtag is its letters, numbers and _: Laravel 4ever is #laravel4ever"
	if g != nil {
		nameHelp = "it must still spell #" + g.Handle + ", ignoring case, spaces and punctuation"
	}
	askName := a.askLine(map[bool]string{true: "New guild: name", false: "Edit #" + handleOf(g) + ": name"}[g == nil], nameHelp, draft.Name, nil)
	askName.done = func(text string) {
		draft.Name = strings.TrimSpace(text)
		if draft.Name == "" || utf8.RuneCountInString(draft.Name) > api.MaxGuildNameLength {
			a.fail("A guild's name is 1 to %d characters.", api.MaxGuildNameLength)
			return
		}
		askDescription := a.askLine("Description", "what the guild is about, up to 500 characters", draft.Description, nil)
		askDescription.done = func(text string) {
			draft.Description = strings.TrimSpace(text)
			if draft.Description == "" || utf8.RuneCountInString(draft.Description) > api.MaxGuildDescriptionLength {
				a.fail("A guild's description is 1 to %d characters.", api.MaxGuildDescriptionLength)
				return
			}
			askEmoji := a.askLine("Emoji", "one emoji, shown where it has no icon", draft.Emoji, nil)
			askEmoji.done = func(text string) {
				draft.Emoji = strings.TrimSpace(text)
				if draft.Emoji == "" {
					a.fail("A guild needs an emoji.")
					return
				}
				a.saveGuild(g, draft, done)
			}
		}
	}
}

func handleOf(g *api.Guild) string {
	if g == nil {
		return ""
	}

	return g.Handle
}

func (a *App) saveGuild(g *api.Guild, draft api.NewGuild, done func(g *api.Guild)) {
	var answer *api.GuildAnswer
	a.act(func(ctx context.Context) (err error) {
		if g == nil {
			answer, err = a.client.CreateGuild(ctx, draft, nil)
		} else {
			answer, err = a.client.UpdateGuild(ctx, g.Handle, draft, nil)
		}
		return err
	}, func(err error) {
		switch {
		case err != nil:
			a.flashError(err)
		case answer.Guild == nil:
			// The moderation flagged it, so it waits for an admin, and the guild stays as it was meanwhile.
			a.flash("%s", tview.Escape(answer.Message))
		default:
			if g == nil {
				a.succeed("Created #%s, with you as its moderator.", tview.Escape(answer.Guild.Handle))
			} else {
				a.succeed("Saved #%s.", tview.Escape(answer.Guild.Handle))
			}
			a.refreshJoinedGuilds()
			done(answer.Guild)
		}
	})
}

// guildBoard is a guild's bulletin board, as its page shows it: the commits posted to it or carrying its hashtag,
// newest first, under the guild and the commit its moderator pinned. c posts to the board.
type guildBoard struct {
	*commitFeed

	handle string
	guild  *api.Guild
	// canModerate tells whether the user is the guild's moderator, who pins a commit to the board with p.
	canModerate bool
	// missing is set once the board answered 404: the guild doesn't exist, or guilds aren't available to the user.
	missing bool
}

func newGuildBoard(app *App, handle string) *guildBoard {
	b := &guildBoard{handle: handle}
	// board is the answer to the first page, which afterReload takes in on the UI goroutine.
	var board *api.GuildBoard
	b.commitFeed = newCommitFeed(app, "#"+handle, emptyState("nothing on this board yet", "c posts the first commit to it."),
		func(ctx context.Context, cursor string) ([]*api.Commit, string, error) {
			page := 1
			if cursor != "" {
				page, _ = strconv.Atoi(cursor)
			}
			res, err := app.client.GuildBoard(ctx, handle, page)
			if isNotFound(err) && page == 1 {
				board = nil
				return nil, "", nil
			}
			if err != nil {
				return nil, "", err
			}
			if page == 1 {
				board = res
			}

			// The pinned commit shows on top, so its place in the list is skipped, as the web skips it.
			var commits []*api.Commit
			for i := range res.Data {
				if res.Pinned == nil || res.Data[i].ID != res.Pinned.ID {
					commits = append(commits, &res.Data[i])
				}
			}
			next := ""
			if res.Next > 0 {
				next = strconv.Itoa(res.Next)
			}

			return commits, next, nil
		})
	b.afterReload = func() {
		if board == nil {
			b.missing, b.guild = true, nil
			b.empty = emptyState("no guild #"+handle, "It may not exist, or guilds may not be available to you yet.")
			b.SetFooter(b.empty...)
			b.Invalidate()
			return
		}
		b.missing = false
		g := board.Guild
		b.guild, b.canModerate = &g, board.CanModerate
		b.pin(board.Pinned)
		if g.Name != "" {
			b.title = "#" + g.Handle
		}
		b.Invalidate()
		b.markRead()
	}
	b.board = handle
	b.divider = b.boardDivider
	b.header = b.headLines
	b.keys = b.boardKeys
	b.hints = b.boardHints

	return b
}

// markRead clears the commits the user missed on the board, as opening it does on the web.
func (b *guildBoard) markRead() {
	if b.guild == nil || !b.guild.IsJoined || b.app.missed(b.handle) == 0 {
		return
	}

	b.app.async(func(ctx context.Context) error {
		return b.app.client.ReadGuild(ctx, b.handle)
	}, func(err error) {
		if err != nil {
			return
		}
		for i := range b.app.joinedGuilds {
			if strings.EqualFold(b.app.joinedGuilds[i].Handle, b.handle) {
				b.app.joinedGuilds[i].MissedCommits = 0
			}
		}
	})
}

// boardDivider marks the commit pinned to the board as the web does.
func (b *guildBoard) boardDivider(prev, c *api.Commit, width int) []string {
	if c == b.pinned {
		return []string{dividerLine("◇ Pinned to board", width)}
	}

	return nil
}

func (b *guildBoard) headLines(width int) []string {
	g := b.guild
	if g == nil {
		if b.missing {
			return nil
		}
		return []string{fmt.Sprintf("   [%s]Reading #%s from /dev/null…[-]", colorMuted, tview.Escape(b.handle))}
	}

	var pills []string
	if g.IsPaused {
		pills = append(pills, pill("paused", colorWarning))
	}
	if g.IsMuted {
		pills = append(pills, pill("muted", colorMuted))
	}
	if g.IsJoined {
		pills = append(pills, pill("✓ joined", colorPrimary))
	}
	if b.canModerate {
		pills = append(pills, pill("you moderate it", colorMuted))
	}

	head := fmt.Sprintf(" %s [%s::b]%s[-::-] [%s]#%s[-]", guildMark(g.GuildBadge), colorInk, tview.Escape(g.Name), colorPrimary, tview.Escape(g.Handle))
	lines := []string{spread(head, strings.Join(pills, " "), width)}
	if g.Description != "" {
		lines = append(lines, wrap(fmt.Sprintf("[%s]%s[-]", colorMuted, tview.Escape(g.Description)), " ", width)...)
	}
	facts := fmt.Sprintf("[%s]%s member%s · e lists them[-]", colorFaint, count(g.MemberCount), plural(g.MemberCount))
	if g.IsPaused {
		facts += fmt.Sprintf(" [%s]· paused until it has a moderator: new posts wait[-]", colorWarning)
	}
	lines = append(lines, " "+facts)

	return append(lines, fmt.Sprintf("[%s]%s[-]", theme.hairline, strings.Repeat("─", max(width, 0))))
}

// ownsKey takes c, which posts to the board rather than to the general logs.
func (b *guildBoard) ownsKey(r rune) bool { return r == 'c' && b.guild != nil }

func (b *guildBoard) boardHints() []hint {
	if b.guild == nil {
		return nil
	}

	hints := []hint{{"c", "post here"}}
	if b.guild.IsJoined {
		hints = append(hints, hint{"J", "leave"})
	} else {
		hints = append(hints, hint{"J", "join"})
	}
	if b.guild.IsMuted {
		hints = append(hints, hint{"M", "unmute"})
	} else {
		hints = append(hints, hint{"M", "mute"})
	}
	hints = append(hints, hint{"e", "members"})
	if b.canModerate {
		if c, ok := b.Selected(); ok && c.ParentID == nil {
			if c == b.pinned {
				hints = append(hints, hint{"p", "unpin from board"})
			} else {
				hints = append(hints, hint{"p", "pin to board"})
			}
		}
		hints = append(hints, hint{"E", "edit guild"})
	} else {
		hints = append(hints, hint{"X", "report guild"})
	}

	return hints
}

func (b *guildBoard) boardKeys(event *tcell.EventKey) *tcell.EventKey {
	g := b.guild
	if g == nil || event.Key() != tcell.KeyRune {
		return event
	}

	switch event.Rune() {
	case 'c':
		if g.IsPaused {
			b.app.fail("#%s is paused until it has a moderator, so its board takes no new posts.", tview.Escape(g.Handle))
			return nil
		}
		b.app.compose(composeOptions{guild: &g.GuildBadge, done: func(*api.Commit) { b.Reload() }})
	case 'J':
		b.app.joinGuild(g, b.Invalidate)
	case 'M':
		b.app.muteGuild(g, b.Invalidate)
	case 'e':
		b.app.push(newGuildMembers(b.app, g.Handle))
	case 'E':
		if !b.canModerate {
			return event
		}
		b.app.editGuild(g, func(*api.Guild) { b.Reload() })
	case 'X':
		if b.canModerate {
			return event
		}
		b.app.reportGuild(g)
	case 'p':
		c, ok := b.Selected()
		if !b.canModerate || !ok {
			return event
		}
		b.togglePin(c)
	default:
		return event
	}

	return nil
}

// togglePin pins a top-level commit of the board in place of the one pinned before, or unpins it, as the
// moderator's Pin to board does.
func (b *guildBoard) togglePin(c *api.Commit) {
	if c.ParentID != nil {
		b.app.fail("Only commits, not replies, can be pinned to the board.")
		return
	}

	pin := c != b.pinned
	b.app.act(func(ctx context.Context) error {
		return b.app.client.PinGuildCommit(ctx, b.handle, c.ID, pin)
	}, func(err error) {
		if err != nil {
			b.app.flashError(err)
			return
		}
		if pin {
			b.app.succeed("Pinned %s to the top of #%s's board.", c.ShortHash, tview.Escape(b.handle))
		} else {
			b.app.succeed("Unpinned %s from the board.", c.ShortHash)
		}
		b.Reload()
	})
}

// newGuildMembers lists a guild's members as its members page does: the moderator first, then the newest joins.
func newGuildMembers(app *App, handle string) *peopleList {
	// moderator is the moderator's id, once the first page said it, and latest what the last first page said, which
	// afterReload takes in on the UI goroutine.
	var moderator, latest *string
	l := newPeopleList(app, "#"+handle+" members", emptyState("nobody is in #"+handle+" yet"), func(ctx context.Context, cursor string) ([]*api.User, string, error) {
		page := 1
		if cursor != "" {
			page, _ = strconv.Atoi(cursor)
		}
		res, err := app.client.GuildMembers(ctx, handle, page)
		if err != nil {
			return nil, "", err
		}
		if page == 1 {
			latest = res.ModeratorID
		}
		next := ""
		if res.Next > 0 {
			next = strconv.Itoa(res.Next)
		}

		return pointers(res.Data), next, nil
	})
	l.afterReload = func() {
		moderator = latest
		l.Invalidate()
	}
	l.render = func(u *api.User, selected bool, width int) []string {
		lines := personLines(u, selected, width)
		if moderator == nil || u.ID != *moderator || len(lines) == 0 {
			return lines
		}
		// The moderator is labeled under their name, as the web's "(moderator)" is beside it.
		bar := " "
		if selected {
			bar = fmt.Sprintf("[%s]▌[-]", colorPrimary)
		}
		label := bar + avatarRoom + pill("moderator", colorPrimary)
		return append(lines[:1], append([]string{label}, lines[1:]...)...)
	}

	return l
}
