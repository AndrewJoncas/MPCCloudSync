package ui

import (
	"image"

	"github.com/andrewjoncas/mpccloudsync/internal/app"
)

// On-screen help: a "?" in the header opens the screen's help page, and a small "?" after a setting's name explains
// just that setting in a dialog.

type helpTopic struct{ title, text string }

// helper screens have a help page.
type helper interface{ Help() []helpTopic }

// Info shows a short explanation in a dialog with one button.
func (u *UI) Info(title, text string) {
	u.modal = &modal{title: title, text: text, yes: "Got it"}
	u.Invalidate()
}

// helpDot draws the small "?" badge centred on (cx, cy).
func helpDot(c *Canvas, cx, cy, rad int) {
	c.Circle(cx, cy, rad, cPanel2)
	c.TextCenter(image.Rect(cx-rad, cy-rad, cx+rad, cy+rad), "?", float64(rad)*1.3, true, cText)
}

// infoAfter puts a "?" right after the label (only where the label has room: not next to a stepper's buttons) of a toggle, stepper or row drawn in r (with the same label and sub as
// that widget) and opens title/text when tapped. Call it after drawing the widget so its tap wins over the row's.
func (u *UI) infoAfter(c *Canvas, r image.Rectangle, label, sub, title, text string) {
	ty := r.Min.Y + r.Dy()/2 + 9
	if sub != "" {
		ty = r.Min.Y + 40
	}
	cx := r.Min.X + 24 + TextWidth(label, 26, true) + 26
	cy := ty - 9
	helpDot(c, cx, cy, 15)
	// a bigger target than the dot: fingers on a 7" screen
	u.onTap(image.Rect(cx-30, cy-26, cx+30, cy+26).Add(image.Pt(c.DX, c.DY)), func() { u.Info(title, text) })
}

// helpScreen shows a screen's help topics as cards that scroll.
type helpScreen struct {
	of     string
	topics []helpTopic
	st     listState
}

func (h *helpScreen) Title() string { return "Help: " + h.of }

func (h *helpScreen) Draw(u *UI, c *Canvas, body image.Rectangle, s *app.Snapshot) {
	view := image.Rect(28, body.Min.Y+20, u.w-200, body.Max.Y-20)
	tw := view.Dx() - 64
	heights := make([]int, len(h.topics))
	total := 0
	for i, t := range h.topics {
		heights[i] = 40 + 40 + 32*len(Wrap(t.text, tw, 22, false)) + 12
		total += heights[i] + 14
	}
	h.st.view = view.Dy()
	h.st.content = total - 14
	h.st.clamp()
	u.hits = append(u.hits, hit{r: view, list: &h.st})
	cc := c.clipped(view)
	y := view.Min.Y - h.st.offset
	for i, t := range h.topics {
		r := image.Rect(view.Min.X, y, view.Max.X, y+heights[i])
		if r.Max.Y > view.Min.Y && r.Min.Y < view.Max.Y {
			cc.RoundRect(r, 16, cPanel)
			cc.Text(r.Min.X+32, r.Min.Y+50, t.title, 26, true, cText)
			cc.Paragraph(r.Min.X+32, r.Min.Y+92, tw, t.text, 22, false, cDim, 32)
		}
		y += heights[i] + 14
	}
	if h.st.content > h.st.view {
		u.scrollButtons(c, u.w-168, view.Min.Y, &h.st)
		track := image.Rect(view.Max.X+6, view.Min.Y, view.Max.X+12, view.Max.Y)
		c.RoundRect(track, 3, cPanel)
		th := max(40, track.Dy()*h.st.view/h.st.content)
		ty := track.Min.Y + (track.Dy()-th)*h.st.offset/max(1, h.st.content-h.st.view)
		c.RoundRect(image.Rect(track.Min.X, ty, track.Max.X, ty+th), 3, cDim)
	}
}

// ---- what each screen says

const (
	helpStatus = "Up to date: nothing waiting. Changes waiting: edits on the MPC or in the cloud that haven't synced yet " +
		"(it checks about once a minute). Offline: no internet; files already on the MPC still open, and changes sync " +
		"when it's back. Sign in again: Microsoft or Google ended the sign-in (after a password change, say); tap it and sign in as the same account. Drive not connected: " +
		"the folder's SD card or drive isn't plugged in; it carries on when you plug it back in."
	helpConflicts = "If a file changed on the MPC and in the cloud before they synced, both are kept. The cloud's version " +
		"keeps the name, and the MPC's is saved next to it as \"name (MPC conflict date time)\". Recent activity lists each one."
	helpFreeUp = "A file you haven't opened for this long is removed from the MPC, but only once it's safely in the cloud. " +
		"It stays in the browser with its name and size, and downloads again the moment you open it (wait for the " +
		"download on big files). Opening a file starts its count again. Never keeps everything on the MPC. Tap - or + " +
		"to step through the usual choices, or tap the number to type any number of days."
	helpKeepAll = "Downloads every file of this folder to the MPC and never frees any up, so all of it works with no " +
		"internet, for a gig say. It still syncs both ways. Turn it off to let unused files go back to the cloud only."
	helpUpdates = "Once a day, Cloud Sync asks mpccloudsync.joncas.me for the newest version number. If there's a newer " +
		"version, it says so here and once when the MPC starts. It also adds this MPC to an install count: a random " +
		"number made on this MPC, the version and the type of chip, so the author can see how many MPCs run each version. " +
		"Nothing about you, your accounts or your files is sent. Turn this off to stop both. " +
		"Updating is up to you: tap Update now when it offers one, or Check now in Settings to look right away. It downloads the new version over a checked " +
		"connection, checks it against its SHA-256 and asks before installing. Running the install command again works too."
	helpDrive = "Where files you open from the cloud are kept, and where the Cloud folder shows up in the browser. " +
		"This version uses SD cards and USB drives only, never the MPC's internal drive. It can only be changed while " +
		"no cloud folders are set up."
	helpMirror = "Off (the default): deleting a file on the MPC leaves its backup in the cloud, so a mistake can't cost " +
		"you the backup. On: the delete is copied too, and the cloud keeps the file in its recycle bin (or trash) for a while."
)

func (h *homeScreen) Help() []helpTopic {
	return []helpTopic{
		{"Accounts", "Each OneDrive and Google Drive you've signed in to, side by side. Tap one to see its storage, sign in again or sign out. Add account signs in another with a QR code."},
		{"+ Cloud folder", "Puts a OneDrive folder in the MPC's browser, under your drive › Cloud. Every file shows up straight away, but only downloads the first time you open it. Changes you make on the MPC go back to OneDrive. (Google Drive can't do this yet: Google only lets this kind of app see the files it made itself.)"},
		{"+ MPC folder", "Keeps one of your folders on an SD card or USB drive in OneDrive or Google Drive. Backed up copies every change up and never removes anything from the MPC. Cloud-backed also frees up space by keeping files you haven't used in the cloud only."},
		{"Status", helpStatus},
		{"Conflicts", helpConflicts},
		{"Top right", "The list icon opens Recent activity: downloads, uploads, conflicts and problems. The gear opens Settings."},
	}
}

func (p *providerScreen) Help() []helpTopic {
	return []helpTopic{
		{"OneDrive", "Personal Microsoft accounts and work or school accounts. Cloud folders (OneDrive folders in the MPC's browser) and MPC folders."},
		{"Google Drive", "Any Google account. MPC folders only: Google only lets an app that signs in with a code see the files it created, so folders already in your Drive can't be shown on the MPC."},
	}
}

func (si *signInScreen) Help() []helpTopic {
	return []helpTopic{
		{"Signing in", "Scan the QR code with your phone, or type the address shown into any browser. Enter the code on screen, then sign in there and approve. The MPC never sees your password, and stays signed in until you sign out."},
		{"Work or school accounts", "Some organizations only let apps in that an admin has approved, or block this kind of sign-in. If Microsoft says you need admin approval, ask your IT department, or use a personal account."},
		{"The code expired", "Codes last about 15 minutes. Go back and start again for a new one."},
	}
}

func (a *accountScreen) Help() []helpTopic {
	return []helpTopic{
		{"Storage", "How much of this account's storage is used, across everything in it, not only what the MPC syncs."},
		{"Sign in again", "Shown when Microsoft or Google has ended the sign-in (a password change, say). Sign in as the same account: its folders stay as they are and carry on where they stopped. Until then they wait; nothing is lost."},
		{"Sign out", "This account's folders leave the MPC's browser. Nothing is deleted from the cloud. For cloud-backed folders you choose: leave the files that are only in the cloud there (nothing is downloaded), or bring everything back first (offered only when it fits)."},
	}
}

func (d *driveScreen) Help() []helpTopic {
	return []helpTopic{
		{"Drive for cloud files", helpDrive},
		{"Which drive", "The one with the most free space is usually best: files you open from the cloud take up room on it until they're freed up."},
	}
}

func (r *remoteBrowseScreen) Help() []helpTopic {
	return []helpTopic{
		{"Choosing a folder", "Tap a folder to go into it, then Use this folder to put it in the MPC's browser. Pick the folders you'll use rather than all of OneDrive: each one is listed on the MPC, but files only download when you open them."},
	}
}

func (l *localBrowseScreen) Help() []helpTopic {
	return []helpTopic{
		{"Choosing an MPC folder", "Go into an SD card or USB drive and pick the folder to keep in the cloud, such as Projects or Samples. The MPC's internal drive isn't offered in this version. Folders that already sync are marked so nothing syncs twice."},
	}
}

func (w *workModeScreen) Help() []helpTopic {
	return []helpTopic{
		{"Keep backed up", "Nothing on the MPC changes. Whenever a file in the folder changes, it's copied to the cloud."},
		{"Cloud-backed, frees space", "The folder stays where it is in the browser and works the same, but files you haven't opened for a while are removed from the MPC once they're safely in the cloud, and download again when you open them."},
		{"Where it goes", "In the cloud it's kept under MPCCloudSync › this MPC's name › the folder's name (in OneDrive, inside Documents), so several MPCs never mix their files."},
	}
}

func (f *folderScreen) Help() []helpTopic {
	return []helpTopic{
		{"Sync now", "Checks the cloud for changes straight away instead of waiting for the next check (about once a minute)."},
		{"Pause", "Stops syncing this folder until you resume. Files already on the MPC still open; changes wait."},
		{"Keep all files on the MPC", helpKeepAll},
		{"Free up after", helpFreeUp + " Default follows the setting in Settings."},
		{"Free up space now", "Removes every file that's safely in the cloud from the MPC right away, whatever the time setting."},
		{"Delete from the cloud too", helpMirror},
		{"Stop syncing", "The folder leaves the browser (a cloud folder) or stops being backed up. Nothing is deleted from the cloud. For a cloud-backed folder you choose: leave the files that are only in the cloud there (nothing is downloaded, and the folder gets a list of them), or bring everything back first (offered only when it fits on the drive). (Removing MPC Cloud Sync downloads nothing: files only in the cloud stay there, and the folder gets a list of them.)"},
		{"Files with odd names", "OneDrive doesn't allow \" * : < > ? / \\ | in names. Files named with them stay on the MPC and are counted as can't sync until you rename them."},
	}
}

func (st *settingsScreen) Help() []helpTopic {
	return []helpTopic{
		{"Drive for cloud files", helpDrive},
		{"Free up after", helpFreeUp + " This is the default; each folder can have its own."},
		{"Check for updates", helpUpdates},
		{"App ID", "The Microsoft and Google app registrations Cloud Sync signs in through. They are built in; SETUP.md (on GitHub) explains how to use your own."},
	}
}

func (a *activityScreen) Help() []helpTopic {
	return []helpTopic{
		{"Recent activity", "The latest downloads, uploads, conflicts and problems, newest first. Blue arrows are downloads, green ones uploads."},
		{"Conflicts", helpConflicts},
	}
}

// updateNotice shows, once after the service starts and only on the home screen while someone is looking, that a
// newer version is out (and any notice published for this version).
func (u *UI) updateNotice(s *app.Snapshot) {
	up := s.Update
	if u.noted || !u.shown || u.modal != nil || up == nil || (up.Newer == "" && len(up.Notices) == 0) {
		return
	}
	if _, home := u.top().(*homeScreen); !home {
		return
	}
	u.noted = true
	title, text := "A message about Cloud Sync", ""
	if up.Newer != "" {
		title = "Update available"
		text = "Cloud Sync " + up.Newer + " is out (this MPC has " + up.Current + "). "
		if up.Message != "" {
			text += up.Message + " "
		}
		if up.CanUpdate {
			text += "Tap Update now to get it, or later in Settings."
		} else {
			text += "To update, run the install command again: see mpccloudsync.joncas.me/setup.html."
		}
	}
	for _, n := range up.Notices {
		if text != "" {
			text += "\n\n"
		}
		text += n
	}
	m := &modal{title: title, text: text + "\n\nYou can turn update checks off in Settings.", yes: "Got it"}
	if up.Newer != "" && up.CanUpdate {
		m.yes, m.no, m.onYes = "Update now", "Later", func() { u.Push(&updateScreen{}) }
	}
	u.modal = m
}

func (p *problemsScreen) Help() []helpTopic {
	return []helpTopic{
		{"Files that can't sync", "Files the cloud refused, or that failed three times in a row. Everything else in the folder carries on. Try again sends them once more (Sync now and a restart do too); a name the cloud doesn't allow fails again until the file is renamed on the MPC, which would break projects that use it."},
		{"Leave on the MPC", "Stops trying, and stops the warning: the folder shows Up to date again. The file stays on the MPC, works as before and is never freed up, but it isn't in the cloud. New problems still warn. Leave all on the MPC does this for every file listed."},
		{"Sync it again", "Undoes Leave on the MPC: the file is tried again now. If it still can't sync, it is back in the list with why."},
	}
}
