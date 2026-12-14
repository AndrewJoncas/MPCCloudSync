package ui

import (
	"image"
	"strings"

	"github.com/andrewjoncas/mpccloudsync/internal/app"
)

// problemsScreen lists a folder's files that can't sync, each with why and what to do, at a size you can read.
type problemsScreen struct {
	id     string
	scroll int
}

func (p *problemsScreen) Title() string { return "Files that can't sync" }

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
	if len(rv.ProblemFiles) == 0 {
		c.Text(x, y, "Nothing left: every file syncs.", 26, true, cGood)
		u.button(c, image.Rect(x, body.Max.Y-100, x+300, body.Max.Y-28), "Close", false, func() { u.Pop() })
		return
	}
	y = c.Paragraph(x, y, w, rv.Label+": "+plural(rv.Status.Problems, "file is", "files are")+
		" left out of syncing. Everything else carries on.", 22, false, cDim, 32) + 16
	badName := false
	for _, pf := range rv.ProblemFiles {
		if y > body.Max.Y-150 {
			c.Text(x, y, "...and more", 22, false, cDim)
			break
		}
		folder, name := "", pf.Path
		if i := strings.LastIndex(pf.Path, "/"); i >= 0 {
			folder, name = strings.ReplaceAll(pf.Path[:i], "/", " › "), pf.Path[i+1:]
		}
		why := pf.Why
		if why == "Name not allowed in the cloud" {
			badName = true
			why += ": rename it in the MPC browser without \" * : < > ? / \\ |"
		}
		// the card's height from the wrapped lines, then the text on it
		h := 40 + 32*len(Wrap(name, w-48, 24, true)) + 4 + 28*len(Wrap(why, w-48, 20, true)) + 8
		if folder != "" {
			h += 28 * len(Wrap("in "+folder, w-48, 20, false))
		}
		c.RoundRect(image.Rect(x, y, x+w, y+h), 14, cPanel)
		yy := c.Paragraph(x+24, y+40, w-48, name, 24, true, cText, 32)
		if folder != "" {
			yy = c.Paragraph(x+24, yy, w-48, "in "+folder, 20, false, cDim, 28)
		}
		c.Paragraph(x+24, yy+4, w-48, why, 20, true, cWarn, 28)
		y += h + 12
	}
	id := rv.ID
	u.button(c, image.Rect(x, body.Max.Y-100, x+360, body.Max.Y-28), "Try again", true, func() {
		u.DoMsg(func() (string, error) {
			u.App.SyncNow(id)
			return "Trying them again", nil
		})
	})
	if badName {
		c.Paragraph(x+390, body.Max.Y-72, w-390, "Renamed files are picked up on their own.", 20, false, cDim, 28)
	}
}
