package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"unicode/utf8"

	"github.com/rivo/tview"

	"github.com/eggplants/dev-null-tui/internal/api"
)

// openIssue opens a bug report or a feature request on GitHub from a draft that starts with /bug or /feature, as the
// web's composer does: text only, and public, so it asks first. When GitHub fails, the draft stays.
func (a *App) openIssue(command, text string, images []attachment, extras commitExtras, failed, sent func()) {
	kind := "bug report"
	if command == api.IssueFeature {
		kind = "feature request"
	}

	switch n := utf8.RuneCountInString(text); {
	case len(images) > 0:
		a.fail("An issue carries text only. ^r takes the images off.")
	case extras.poll != nil:
		a.fail("An issue can't ask a poll. ^l takes it off.")
	case extras.at != nil:
		a.fail("An issue is opened now, not later. ^t takes the time off.")
	case extras.author != "":
		a.fail("An issue is opened as you. Alt+a and an empty handle posts as you.")
	case n < api.MinIssueLength || n > maxBodyLength:
		a.fail("Say what's wrong or what you'd like in %d to %d characters after %s.", api.MinIssueLength, maxBodyLength, command)
	default:
		// Unlike choose, any way out but Open it hands the draft back to the composer.
		modal := tview.NewModal().
			SetText(fmt.Sprintf("Open a public %s on GitHub as you? Its first # heading, or else its first line, is the title.", kind)).
			AddButtons([]string{"Cancel", "Open it"}).
			SetDoneFunc(func(_ int, label string) {
				a.closeModal("issue")
				if label != "Open it" {
					failed()
					return
				}
				a.sendIssue(command, text, kind, failed, sent)
			})
		styleModal(modal)
		a.openModal("issue", modal)
		return
	}
	failed()
}

func (a *App) sendIssue(command, text, kind string, failed, sent func()) {
	var issue *api.Issue
	a.act(func(ctx context.Context) (err error) {
		issue, err = a.client.CreateIssue(ctx, command, text, a.issueEnvironment())
		return err
	}, func(err error) {
		var apiErr *api.Error
		switch {
		case errors.As(err, &apiErr) && apiErr.Code == "github_issue_unanswered":
			a.fail("GitHub didn't answer, so the %s may be open anyway. Check github.com/dev-null-sh/dev-null.sh/issues before trying again; the draft is still here.", kind)
			failed()
		case errors.As(err, &apiErr) && apiErr.Code == "github_issue_refused":
			a.fail("GitHub didn't open the %s. The draft is still here: ^s tries again.", kind)
			failed()
		case err != nil:
			a.flashError(err)
			failed()
		default:
			sent()
			a.closeModal("compose")
			a.succeed("Opened #%d: %s", issue.Number, tview.Escape(issue.URL))
		}
	})
}

// issueEnvironment is what an issue says about where it was written, in the web's fields, as far as a terminal has
// them.
func (a *App) issueEnvironment() api.IssueEnvironment {
	env := api.IssueEnvironment{
		Browser: "dn (terminal client)",
		OS:      runtime.GOOS + "/" + runtime.GOARCH,
	}
	if a.screen != nil {
		w, h := a.screen.Size()
		env.Viewport = fmt.Sprintf("%dx%d cells", w, h)
	}
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if lang, _, _ := strings.Cut(os.Getenv(name), "."); lang != "" && lang != "C" && lang != "POSIX" {
			env.Language = strings.ReplaceAll(lang, "_", "-")
			break
		}
	}
	env.ColorScheme = "light"
	if theme.dark {
		env.ColorScheme = "dark"
	}
	if len(a.tabs) > 0 {
		env.Page = a.top().Title()
	}

	for _, s := range []*string{&env.Browser, &env.OS, &env.Viewport, &env.Language, &env.Page} {
		if utf8.RuneCountInString(*s) > 100 {
			*s = string([]rune(*s)[:100])
		}
	}

	return env
}
