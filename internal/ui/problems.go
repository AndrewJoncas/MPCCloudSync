package ui

import (
	"image"
	"image/color"
	"strings"

	"github.com/andrewjoncas/mpccloudsync/internal/app"
	"github.com/andrewjoncas/mpccloudsync/internal/vault"
)

func providerWord(s *app.Snapshot, acct string) string {
	for _, a := range s.Accounts {
		if a.ID == acct && a.Provider == "gdrive" {
			return "Google Drive"
		}
	}
	return "OneDrive"
}

// problemsScreen lists a folder's files that can't sync, each with why, at a size you can read. Each can be left on
// the MPC only (it stops being tried and warned about); the ones left are listed under the others, to sync again.
type problemsScreen struct {
	id     string
	scroll int
}

func (p *problemsScreen) Title() string { return "Files that can't sync" }

// problemWhy is the sentence for why a file can't sync.
func problemWhy(s *app.Snapshot, rv *app.RootView, pf vault.ProblemFile) string {
	why := pf.Why
	if vault.IsNameProblem(why) {
		why = "Not synced: " + providerWord(s, rv.Account) + " doesn't allow this name, because " +
			strings.TrimPrefix(strings.TrimPrefix(why, vault.NameNotAllowed), ": ")
		if pf.Dir {
			why += ". The folder and everything in it stay on the MPC only"
		}
	}
	return why
}

func (p *problemsScreen) Draw(u *UI, c *Canvas, body image.Rectangle, s *app.Snapshot) {
	var rv *app.RootView
	for i := range s.Roots {
		if s.Roots[i].ID == p.id {
			rv = &s.Roots[i]
		}
	}
	if rv == nil {
		u.Pop()
		return
	}
	x, w := 28, u.w-56
	y := body.Min.Y + 52
	id := rv.ID
	if len(rv.ProblemFiles) == 0 && len(rv.LeftFiles) == 0 {
		c.Text(x, y, "Nothing left: every file syncs.", 26, true, cGood)
		u.button(c, image.Rect(x, body.Max.Y-100, x+300, body.Max.Y-28), "Close", false, func() { u.Pop() })
		return
	}
	bottom := body.Max.Y - 120 // the buttons' bar
	if len(rv.ProblemFiles) == 0 {
		bottom = body.Max.Y - 20
	}
	badName := false
	// one card: the name, its folder, and a line under them; a button on the right
	card := func(pf vault.ProblemFile, line string, lineCol color.Color, btn string, act func()) bool {
		folder, name := "", pf.Path
		if i := strings.LastIndex(pf.Path, "/"); i >= 0 {
			folder, name = strings.ReplaceAll(pf.Path[:i], "/", " › "), pf.Path[i+1:]
		}
		tw := w - 48 - 270
		h := 36 + 32*len(Wrap(name, tw, 24, true)) + 4 + 28*len(Wrap(line, tw, 20, true)) + 10
		if folder != "" {
			h += 28 * len(Wrap("in "+folder, tw, 20, false))
		}
		h = max(h, 100)
		if y+h > bottom {
			c.Text(x, y+30, "...and more", 22, false, cDim)
			y = bottom
			return false
		}
		c.RoundRect(image.Rect(x, y, x+w, y+h), 14, cPanel)
		yy := c.Paragraph(x+24, y+36, tw, name, 24, true, cText, 32)
		if folder != "" {
			yy = c.Paragraph(x+24, yy, tw, "in "+folder, 20, false, cDim, 28)
		}
		c.Paragraph(x+24, yy+4, tw, line, 20, true, lineCol, 28)
		u.button(c, image.Rect(x+w-260, y+(h-64)/2, x+w-20, y+(h-64)/2+64), btn, false, act)
		y += h + 12
		return true
	}
	if n := len(rv.ProblemFiles); n > 0 {
		what := plural(rv.Status.Problems, "file is", "files are")
		for _, pf := range rv.ProblemFiles {
			if pf.Dir {
				what = plural(rv.Status.Problems, "item is", "items are")
			}
		}
		y = c.Paragraph(x, y, w, rv.Label+": "+what+" left out of syncing. Everything else carries on. Leave one on "+
			"the MPC only to stop the warning: it isn't synced or freed up, and you can sync it again later.", 22, false, cDim, 32) + 16
		for _, pf := range rv.ProblemFiles {
			badName = badName || vault.IsNameProblem(pf.Why)
			path := pf.Path
			if !card(pf, problemWhy(s, rv, pf), cWarn, "Leave on MPC", func() {
				u.DoMsg(func() (string, error) {
					_, err := u.App.LeaveOnMPC(id, path)
					return "Left on the MPC only", err
				})
			}) {
				break
			}
		}
	}
	if len(rv.LeftFiles) > 0 && y < bottom-140 {
		y += 12
		sectionLabel(c, x, y+20, "Left on the MPC only ("+itoa(rv.Status.Left)+")")
		y += 44
		for _, pf := range rv.LeftFiles {
			line := "Not synced or freed up: it stays on the MPC."
			switch {
			case vault.IsNameProblem(pf.Why):
				line = problemWhy(s, rv, pf) + "." // it already says it stays on the MPC, not synced
			case pf.Why != "":
				line = pf.Why + ". " + line
			}
			path := pf.Path
			if !card(pf, line, cDim, "Sync it again", func() {
				u.DoMsg(func() (string, error) {
					_, err := u.App.SyncAgain(id, path)
					return "Syncing it again", err
				})
			}) {
				break
			}
		}
	}
	if len(rv.ProblemFiles) == 0 {
		return
	}
	u.button(c, image.Rect(x, body.Max.Y-100, x+260, body.Max.Y-28), "Try again", true, func() {
		u.DoMsg(func() (string, error) {
			u.App.SyncNow(id)
			return "Trying them again", nil
		})
	})
	u.button(c, image.Rect(x+280, body.Max.Y-100, x+620, body.Max.Y-28), "Leave all on the MPC", false, func() {
		u.DoMsg(func() (string, error) {
			n, err := u.App.LeaveOnMPC(id)
			return plural(n, "file", "files") + " left on the MPC only", err
		})
	})
	if badName {
		c.Paragraph(x+650, body.Max.Y-96, w-650, "These names can't be used on Windows either. Renaming one would "+
			"break projects that use it.", 18, false, cDim, 24)
	}
}
