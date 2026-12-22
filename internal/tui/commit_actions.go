package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rivo/tview"

	"github.com/eggplants/dev-null-tui/internal/api"
)

// isMine tells whether the user wrote c.
func (a *App) isMine(c *api.Commit) bool {
	return a.me != nil && c.Author != nil && c.Author.ID == a.me.ID
}

// togglePin pins one of the user's top-level commits to their profile, in place of the one pinned before, or unpins
// it, as Pin does on the web.
func (f *commitFeed) togglePin(c *api.Commit) {
	switch {
	case !f.app.isMine(c):
		f.app.fail("You can only pin your own commits.")
		return
	case c.ParentID != nil:
		f.app.fail("Only commits, not replies, can be pinned.")
		return
	case c.Guild != nil:
		f.app.fail("A commit posted to #%s's board stays off your profile, so it can't be pinned there.", tview.Escape(c.Guild.Handle))
		return
	}

	pin := !c.IsPinned
	var updated *api.Commit
	f.app.act(func(ctx context.Context) (err error) {
		updated, err = f.app.client.Pin(ctx, c.ID, pin)
		return err
	}, func(err error) {
		if err != nil {
			f.app.flashError(err)
			return
		}

		updated.ID = c.ID
		f.app.setPinned(c, updated.IsPinned)
		if updated.IsPinned {
			f.app.succeed("Pinned %s to the top of your profile.", c.ShortHash)
		} else {
			f.app.succeed("Unpinned %s.", c.ShortHash)
		}
	})
}

// setPinned takes it into every view that c is the user's one pinned commit now, or that they have none.
func (a *App) setPinned(c *api.Commit, pinned bool) {
	a.views(func(v view) {
		h, ok := v.(commitHolder)
		if !ok {
			return
		}
		h.eachCommit(func(other *api.Commit) {
			if a.isMine(other) {
				other.IsPinned = pinned && other.ID == c.ID
			}
		})
		if p, ok := v.(*profileView); ok && p.isMe() && p.profile != nil {
			var top *api.Commit
			if pinned {
				copied := *c
				copied.IsPinned = true
				top = &copied
			}
			p.profile.PinnedCommit = top
			if f, ok := p.tabs[0].(*commitFeed); ok {
				f.pin(top)
			}
		}
		h.Invalidate()
	})
}

// deleted is the commit the user deleted last, which they can still undo until the window closes.
type deleted struct {
	commit *api.Commit
	at     time.Time
}

func (d *deleted) undoable() bool {
	return d != nil && time.Since(d.at) < api.RestoreWindow*time.Second
}

// undoDelete brings back the commit the user deleted last, as Undo does on the web within its 30 seconds.
func (a *App) undoDelete() {
	d := a.lastDeleted
	if !d.undoable() {
		a.flash("Nothing to undo: a deleted commit can only come back for %d seconds.", api.RestoreWindow)
		return
	}

	a.act(func(ctx context.Context) error {
		_, err := a.client.Restore(ctx, d.commit.ID)
		return err
	}, func(err error) {
		if err != nil {
			a.flashError(err)
			return
		}
		a.lastDeleted = nil
		a.views(func(v view) {
			if _, ok := v.(commitHolder); ok && loaded(v) {
				v.Reload()
			}
		})
		a.succeed("Restored %s.", d.commit.ShortHash)
	})
}

// vote asks which of a poll's options to vote for and votes for it, showing the results it answers with.
func (f *commitFeed) vote(c *api.Commit) {
	p := c.Poll
	switch {
	case p == nil:
		f.app.flash("This commit has no poll.")
		return
	case p.IsClosed:
		f.app.flash("This poll is closed.")
		return
	case p.HasVoted:
		f.app.flash("You voted on this poll already.")
		return
	}

	labels := make([]string, 0, len(p.Options)+1)
	for _, o := range p.Options {
		labels = append(labels, o.Label)
	}
	labels = append(labels, "Cancel")

	f.app.choose("Vote for", labels, func(label string) {
		for _, o := range p.Options {
			if o.Label != label {
				continue
			}
			option := o.ID
			var updated *api.Commit
			f.app.act(func(ctx context.Context) (err error) {
				updated, err = f.app.client.Vote(ctx, c.ID, option)
				return err
			}, func(err error) {
				if err != nil {
					f.app.flashError(err)
					return
				}
				updated.ID = c.ID
				c.Poll = updated.Poll
				f.app.updateCommit(c)
				f.app.succeed("Voted for %s.", label)
			})
			return
		}
	})
}

// toggleTranslation shows a commit in the language the user reads commits in, as Translate does on the web, or
// its own words again.
func (f *commitFeed) toggleTranslation(c *api.Commit) {
	if c.Translation != nil {
		c.Translation = nil
		f.app.flash("Showing %s as written.", c.ShortHash)
		f.Invalidate()
		return
	}
	if c.DeletedAt != nil || c.Body == "" {
		f.app.flash("There is nothing to translate.")
		return
	}

	var t *api.Translation
	f.app.act(func(ctx context.Context) error {
		language, err := f.app.translationLanguage(ctx)
		if err != nil {
			return err
		}
		t, err = f.app.client.Translate(ctx, c.ID, language)
		return err
	}, func(err error) {
		var apiErr *api.Error
		switch {
		case errors.As(err, &apiErr) && apiErr.Status == 503:
			f.app.fail("Couldn't translate %s. Press t to try again.", c.ShortHash)
		case err != nil:
			f.app.flashError(err)
		case !t.Available:
			f.app.flash("%s is in your language already.", c.ShortHash)
		case t.Translated == nil:
			f.app.flash("The translation isn't ready yet. Press t again in a moment.")
		default:
			c.Translation = t
			f.app.flash("t shows %s as written again.", c.ShortHash)
			f.Invalidate()
		}
	})
}

// translationLanguage is the language the user has commits translated into, asked for once. Call it off the UI
// goroutine.
func (a *App) translationLanguage(ctx context.Context) (string, error) {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()

	if a.language == "" {
		settings, err := a.client.Settings(ctx)
		if err != nil {
			return "", err
		}
		a.language = "en"
		if settings.TranslationLanguage != nil && *settings.TranslationLanguage != "" {
			a.language = *settings.TranslationLanguage
		}
	}

	return a.language, nil
}

// showStars lists who starred a commit.
func (f *commitFeed) showStars(c *api.Commit) {
	if c.StarsCount == 0 {
		f.app.flash("Nobody starred %s yet.", c.ShortHash)
		return
	}

	id := c.ID
	l := newPeopleList(f.app, fmt.Sprintf("Stars on %s", c.ShortHash), emptyState("no stars yet"), func(ctx context.Context, cursor string) ([]*api.User, string, error) {
		page, err := f.app.client.Stars(ctx, id, cursor)
		if err != nil {
			return nil, "", err
		}

		return pointers(page.Data), page.NextCursor, nil
	})
	f.app.push(l)
}

// sendInRemotes asks whom to send a commit to and pushes them a link to it in Remotes, then opens the remote, as Send
// in Remotes does on the web.
func (f *commitFeed) sendInRemotes(c *api.Commit) {
	a := f.app
	switch {
	case a.me == nil || a.me.Remotes == nil:
		a.fail("Remotes are off. g s turns them on.")
		return
	case c.Status != "approved" || c.DeletedAt != nil:
		a.fail("Only a commit everyone can see can be sent.")
		return
	}

	a.pickCandidate("Send "+c.ShortHash+" in Remotes", "share", "", func(u *api.User) {
		if u.Username == a.me.Username {
			a.fail("That's you.")
			return
		}
		a.confirm(fmt.Sprintf("Send %s to @%s? They get a link to it in Remotes.", c.ShortHash, u.Username), func() {
			remote := api.Remote{Handle: u.Username}
			a.act(func(ctx context.Context) error {
				_, err := a.client.Push(ctx, remote, api.NewMessage{Body: c.HTMLURL, ClientID: newUUID()}, nil)
				return err
			}, func(err error) {
				if err != nil {
					a.flashError(err)
					return
				}
				a.succeed("Sent %s to @%s.", c.ShortHash, u.Username)
				a.reloadInbox(nil)
				a.push(newRemoteThread(a, remote, "@"+u.Username))
			})
		})
	})
}

// openMention opens the profile of someone the commit mentions, asking whose when it mentions more than one. A
// mention leads to the profile it captured, by its id, so it still finds them once they rename and someone else takes
// the handle, as the web's mention links do.
func (f *commitFeed) openMention(c *api.Commit) {
	var mentions []api.Mention
	seen := map[string]bool{}
	for _, m := range c.Mentions {
		if key := strings.ToLower(m.Username); !seen[key] {
			seen[key] = true
			mentions = append(mentions, m)
		}
	}

	switch {
	case len(mentions) == 0:
		f.app.flash("This commit mentions nobody. u opens its author.")
	case len(mentions) == 1:
		f.app.openMention(mentions[0])
	case len(mentions) <= 4:
		buttons := make([]string, len(mentions))
		for i, m := range mentions {
			buttons[i] = "@" + m.Username
		}
		f.app.choose("Whose profile?", buttons, func(label string) {
			for _, m := range mentions {
				if "@"+m.Username == label {
					f.app.openMention(m)
				}
			}
		})
	default:
		input := f.app.askLine("Whose profile?", "one of the @handles it mentions", "@", func(text string) []string {
			q := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(text), "@"))
			var entries []string
			for _, m := range mentions {
				if strings.HasPrefix(strings.ToLower(m.Username), q) {
					entries = append(entries, "@"+m.Username)
				}
			}
			return entries
		})
		input.done = func(text string) {
			handle := strings.TrimPrefix(strings.TrimSpace(text), "@")
			for _, m := range mentions {
				if strings.EqualFold(m.Username, handle) {
					f.app.openMention(m)
					return
				}
			}
			if handle != "" {
				f.app.goToRef("@" + handle)
			}
		}
	}
}

// openMention opens the profile a mention captured, under the handle it has now, or by its handle when it captured
// none, as an "@handle" that was nobody's then may be someone's since.
func (a *App) openMention(m api.Mention) {
	if m.ID == nil {
		if m.Kind == api.ProfileOrganization {
			a.push(newOrganization(a, m.Username, nil))
			return
		}
		a.push(newProfile(a, m.Username))
		return
	}

	var org *api.Organization
	var profile *api.Profile
	a.act(func(ctx context.Context) (err error) {
		org, profile, err = a.client.MentionedProfile(ctx, m)
		return err
	}, func(err error) {
		switch {
		case err != nil:
			a.flashError(err)
		case org != nil:
			a.push(newOrganization(a, org.Data.Username, org))
		case profile != nil && profile.Data.Username != "":
			a.push(newProfile(a, profile.Data.Username))
		}
	})
}
