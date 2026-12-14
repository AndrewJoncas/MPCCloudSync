package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andrewjoncas/mpccloudsync/internal/device"
	"github.com/andrewjoncas/mpccloudsync/internal/fakegraph"
	"github.com/andrewjoncas/mpccloudsync/internal/vault"
)

// Uninstalling offline downloads nothing: a cloud-backed folder gets back exactly the files on the MPC (new, not yet
// uploaded ones included) plus a note listing what stays in the cloud; a cloud folder's edit that never reached the
// cloud is kept under the drive; nothing of the add-in is left on the drive.
func TestReleaseAll(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root for FUSE")
	}
	if _, err := os.Stat("/dev/fuse"); err != nil {
		t.Skip("no FUSE")
	}
	vault.FetchTimeout = 5 * time.Second
	fg := fakegraph.New()
	fg.Start()
	fg.Put("/Samples/pad.wav", []byte("PAD"))

	base := t.TempDir()
	drive := filepath.Join(base, "drive")
	os.MkdirAll(drive, 0o755)
	device.DrivesHook = func() []device.Drive { return []device.Drive{{Path: drive, Label: "SDCARD", FS: "exfat"}} }
	defer func() { device.DrivesHook = nil }()
	a, cancel := newApp(t, fg, filepath.Join(base, "addin"), drive)
	defer cancel()
	if err := a.SetStorageDrive(drive); err != nil {
		t.Fatal(err)
	}
	a.StartSignIn("onedrive")
	waitFor(t, "sign-in", func() bool { s := a.Snapshot(); return s.SignIn != nil && s.SignIn.State == "done" })
	acct := a.Snapshot().Accounts[0].ID
	a.CancelSignIn()

	if err := a.AddCloudFolder(acct, "/Samples", false); err != nil {
		t.Fatal(err)
	}
	mp := filepath.Join(drive, "Cloud", "OneDrive", "Samples")
	waitFor(t, "cloud folder", func() bool { _, err := os.Stat(filepath.Join(mp, "pad.wav")); return err == nil })
	if b, err := os.ReadFile(filepath.Join(mp, "pad.wav")); err != nil || string(b) != "PAD" { // proves downloads are counted
		t.Fatalf("pad %q %v", b, err)
	}
	bk := filepath.Join(drive, "Kits")
	os.MkdirAll(bk, 0o755)
	os.WriteFile(filepath.Join(bk, "kit.xpm"), []byte("KIT"), 0o644)
	if err := a.AddWorkingFolder(acct, bk, vault.KindBackup); err != nil {
		t.Fatal(err)
	}

	proj := filepath.Join(drive, "Projects")
	os.MkdirAll(filepath.Join(proj, "Song"), 0o755)
	os.WriteFile(filepath.Join(proj, "Song", "Song.xpj"), []byte("song"), 0o644)
	os.WriteFile(filepath.Join(proj, "Song", "Vox.wav"), []byte("VOX"), 0o644)
	if err := a.AddWorkingFolder(acct, proj, vault.KindCloudBacked); err != nil {
		t.Fatal(err)
	}
	remote := "/Documents/MPCCloudSync/" + a.Snapshot().DeviceName + "/Projects/Song/Vox.wav"
	waitFor(t, "upload", func() bool { _, ok := fg.Get(remote); return ok })
	var projID string
	for _, r := range a.Snapshot().Roots {
		if r.Kind == "cloudbacked" {
			projID = r.ID
		}
	}
	waitFor(t, "all uploaded", func() bool {
		for _, r := range a.Snapshot().Roots {
			if r.ID == projID && r.Status.Pending == 0 && len(r.Status.Transfers) == 0 {
				return true
			}
		}
		return false
	})
	a.FreeUpNow(projID) // Song.xpj and Vox.wav: in the cloud only now
	if _, err := os.Stat(filepath.Join(drive, ".mpccloudsync")); err != nil {
		t.Fatal("no store on the drive")
	}

	// offline from here: changes that can't be uploaded
	fg.Close()
	os.WriteFile(filepath.Join(proj, "Song", "Take 2.wav"), []byte("TAKE2"), 0o644)
	os.WriteFile(filepath.Join(mp, "edited.wav"), []byte("EDIT"), 0o644)
	time.Sleep(300 * time.Millisecond)
	fetches := 0
	for _, r := range fg.Requests {
		if strings.HasSuffix(r, "/content") && strings.HasPrefix(r, "GET") {
			fetches++
		}
	}

	start := time.Now()
	lines, err := a.ReleaseAll()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("took %v:\n%s", time.Since(start), strings.Join(lines, "\n"))
	if time.Since(start) > 75*time.Second {
		t.Fatal("waited too long offline")
	}
	n := 0
	for _, r := range fg.Requests {
		if strings.HasSuffix(r, "/content") && strings.HasPrefix(r, "GET") {
			n++
		}
	}
	if fetches == 0 {
		t.Fatal("the download counter saw nothing (it would miss downloads)")
	}
	if n != fetches {
		t.Fatalf("downloaded %d files while releasing", n-fetches)
	}
	if b, err := os.ReadFile(filepath.Join(bk, "kit.xpm")); err != nil || string(b) != "KIT" {
		t.Fatalf("backed-up folder changed: %q %v", b, err)
	}

	// the cloud-backed folder: a plain folder with what was on the MPC, and the list
	if strings.Contains(mountsText(), proj) || strings.Contains(mountsText(), mp) {
		t.Fatal("still mounted")
	}
	if b, err := os.ReadFile(filepath.Join(proj, "Song", "Take 2.wav")); err != nil || string(b) != "TAKE2" {
		t.Fatalf("the new file %q %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(proj, "Song", "Vox.wav")); !os.IsNotExist(err) {
		t.Fatalf("a cloud-only file was downloaded: %v", err)
	}
	note, err := os.ReadFile(filepath.Join(proj, NoteName))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Song/Vox.wav", "Song/Song.xpj", "OneDrive › Documents › MPCCloudSync › " + a.cfg.DeviceName + " › Projects"} {
		if !strings.Contains(string(note), want) {
			t.Fatalf("note doesn't say %q:\n%s", want, note)
		}
	}
	if strings.Contains(string(note), "Take 2") {
		t.Fatalf("note lists a file that's on the MPC:\n%s", note)
	}

	// the cloud folder: gone from the browser, the edit kept
	if b, err := os.ReadFile(filepath.Join(drive, RescueDir, "Samples", "edited.wav")); err != nil || string(b) != "EDIT" {
		t.Fatalf("the edit that never uploaded %q %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(drive, "Cloud")); !os.IsNotExist(err) {
		t.Fatalf("Cloud folder left behind: %v", err)
	}
	if _, err := os.Stat(filepath.Join(drive, ".mpccloudsync")); !os.IsNotExist(err) {
		t.Fatalf("store left behind: %v", err)
	}
	if len(a.cfg.Roots) != 0 {
		t.Fatalf("folders left in the settings: %d", len(a.cfg.Roots))
	}
}
