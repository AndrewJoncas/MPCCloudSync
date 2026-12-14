package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/andrewjoncas/mpccloudsync/internal/vault"
)

// NoteName is the file left in a cloud-backed folder, when it's released, listing what stayed in the cloud.
const NoteName = "In the cloud only - MPC Cloud Sync.txt"

// RescueDir is where a released cloud folder's changes that never reached the cloud are put, under the drive.
const RescueDir = "MPC Cloud Sync - not uploaded"

// ReleaseAll stops syncing every folder without downloading anything, before an uninstall. Files in the cloud are
// safe there and may not even fit on the drive, so they stay in the cloud:
//   - a cloud-backed folder becomes a plain folder again with the files that are on the MPC, plus a note listing the
//     ones in the cloud only (and where they are);
//   - a backed-up folder was always a plain folder: it just stops being backed up;
//   - a cloud folder leaves the browser; changes made on the MPC that never reached the cloud are moved to
//     <drive>/MPC Cloud Sync - not uploaded/<folder>.
//
// It tries one last upload first (a minute at most, all folders together) and needs no network otherwise. It returns
// a line per folder saying what happened.
func (a *App) ReleaseAll() ([]string, error) {
	a.mu.Lock()
	var rts []*rootRT
	for _, rt := range a.roots {
		rts = append(rts, rt)
	}
	a.mu.Unlock()
	sort.Slice(rts, func(i, j int) bool { return rts[i].r.Spec.Label < rts[j].r.Spec.Label })

	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	pctx, cancel := context.WithTimeout(ctx, time.Minute)
	for _, rt := range rts {
		if pctx.Err() == nil {
			rt.r.Push(pctx)
		}
	}
	cancel()

	var lines []string
	drives := map[string]bool{}
	for _, rt := range rts {
		s := rt.r.SpecCopy()
		var line string
		var err error
		switch s.Kind {
		case vault.KindCloudBacked:
			line, err = a.releaseCloudBacked(rt)
		case vault.KindCloud:
			line, err = a.releaseCloudFolder(rt)
		default:
			n := len(rt.r.NotUploaded())
			a.stopRoot(rt)
			os.RemoveAll(s.StoreDir)
			line = s.Label + ": no longer syncing. The folder is unchanged."
			if n > 0 {
				line += " " + plural(n, "recent change wasn't", "recent changes weren't") + " uploaded and remain in the folder."
			}
		}
		if err != nil {
			return lines, fmt.Errorf("%s: %w", s.Label, err)
		}
		lines = append(lines, line)
		if s.Drive != "" {
			drives[s.Drive] = true
		}
		a.mu.Lock()
		delete(a.roots, s.ID)
		a.removeSpecLocked(s.ID)
		a.saveConfig()
		a.mu.Unlock()
	}
	for d := range drives { // the add-in's own folders, once empty
		os.Remove(filepath.Join(d, ".mpccloudsync", "roots"))
		os.Remove(filepath.Join(d, ".mpccloudsync"))
	}
	a.Stop()
	return lines, nil
}

func (a *App) releaseCloudBacked(rt *rootRT) (string, error) {
	s := rt.r.SpecCopy()
	cloud := rt.r.CloudOnlyFiles()
	where := a.cloudWhere(s)
	a.stopRoot(rt)
	if s.MountPath != "" {
		if _, err := a.takeStray(rt.r, s.MountPath); err != nil {
			return "", err
		}
		if err := os.Remove(s.MountPath); err != nil {
			return "", fmt.Errorf("Couldn't empty %s. Details: %w", s.MountPath, err)
		}
	}
	if err := os.Rename(rt.r.FilesDir(), s.LocalPath); err != nil {
		return "", fmt.Errorf("Couldn't restore the folder. Its files are in %s. Details: %w", rt.r.FilesDir(), err)
	}
	line := s.Label + ": a plain folder again, with every file that was on the MPC."
	if len(cloud) > 0 {
		if err := os.WriteFile(filepath.Join(s.LocalPath, NoteName), []byte(cloudNote(s.Label, where, cloud)), 0o644); err != nil {
			return "", fmt.Errorf("Couldn't write the list of cloud-only files. Details: %w", err)
		}
		line += fmt.Sprintf(" %s remain in %s only and are listed in \"%s\".", plural(len(cloud), "file", "files"), where, NoteName)
	}
	os.RemoveAll(s.StoreDir)
	return line, nil
}

func (a *App) releaseCloudFolder(rt *rootRT) (string, error) {
	s := rt.r.SpecCopy()
	notUp := rt.r.NotUploaded()
	a.stopRoot(rt)
	line := s.Label + ": removed from the MPC's Browser. The folder remains in " + a.cloudWhere(s) + "."
	if len(notUp) > 0 {
		drive := s.Drive
		if drive == "" {
			drive = filepath.Dir(filepath.Dir(filepath.Dir(s.MountPath))) // <drive>/Cloud/<provider>/<folder>
		}
		to := filepath.Join(drive, RescueDir, s.Label)
		for _, p := range notUp {
			dst := filepath.Join(to, filepath.FromSlash(p))
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return "", err
			}
			if err := os.Rename(filepath.Join(rt.r.FilesDir(), filepath.FromSlash(p)), dst); err != nil {
				return "", fmt.Errorf("Couldn't keep %s, which hasn't synced yet. Details: %w", p, err)
			}
		}
		line += " " + plural(len(notUp), "change made on the MPC didn't reach the cloud and is", "changes made on the MPC didn't reach the cloud and are") + " saved in " + to + "."
	}
	if s.MountPath != "" {
		os.Remove(s.MountPath) // empty once unmounted
		os.Remove(filepath.Dir(s.MountPath))
		os.Remove(filepath.Dir(filepath.Dir(s.MountPath)))
	}
	os.RemoveAll(s.StoreDir)
	return line, nil
}

// cloudWhere says where a folder is in the cloud, the way a person would find it: "OneDrive › MPCCloudSync › …".
func (a *App) cloudWhere(s vault.Spec) string {
	a.mu.Lock()
	label := "the cloud"
	if ac := a.accounts[s.Account]; ac != nil && ac.file.Label != "" {
		label = ac.file.Label
	}
	a.mu.Unlock()
	parts := []string{label}
	for _, p := range strings.Split(strings.Trim(s.RemotePath, "/"), "/") {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, " › ")
}

func cloudNote(label, where string, files []vault.CloudFile) string {
	var b strings.Builder
	fmt.Fprintf(&b, "MPC Cloud Sync was removed from this MPC. \"%s\" is a plain folder again, with every file that\n", label)
	b.WriteString("was on the MPC. These files are in the cloud only and weren't downloaded:\n\n")
	fmt.Fprintf(&b, "    %s\n\n", where)
	var stale []vault.CloudFile
	for _, f := range files {
		if f.Stale {
			stale = append(stale, f)
			continue
		}
		fmt.Fprintf(&b, "%s  (%s)\n", f.Path, sizeText(f.Size))
	}
	if len(stale) > 0 {
		b.WriteString("\nThese files are newer in the cloud. This folder has an older copy of each:\n\n")
		for _, f := range stale {
			fmt.Fprintf(&b, "%s  (%s)\n", f.Path, sizeText(f.Size))
		}
	}
	b.WriteString("\nTo use them, open them on a computer or phone, or copy them back to this folder.\n")
	return b.String()
}

func sizeText(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%d KB", n>>10)
	}
	return fmt.Sprintf("%d bytes", n)
}

// roomFor checks that a cloud-backed folder's cloud-only files fit on its drive before "Bring back to the MPC"
// downloads them (with 64 MB to spare).
func roomFor(rt *rootRT) error {
	var need int64
	for _, f := range rt.r.CloudOnlyFiles() {
		need += f.Size
	}
	if need == 0 {
		return nil
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(rt.r.FilesDir(), &st); err != nil {
		return nil // can't tell: try, and let a full drive stop it
	}
	free := int64(st.Bavail) * int64(st.Bsize)
	if need+64<<20 > free {
		return fmt.Errorf("Downloading %s needs %s, but its drive has %s free. Free up space on the drive first, or leave the "+
			"files in the cloud.", rt.r.Spec.Label, sizeText(need), sizeText(free))
	}
	return nil
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
