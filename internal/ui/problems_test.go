package ui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andrewjoncas/mpccloudsync/internal/app"
	"github.com/andrewjoncas/mpccloudsync/internal/device"
	"github.com/andrewjoncas/mpccloudsync/internal/fakegraph"
	"github.com/andrewjoncas/mpccloudsync/internal/vault"
)

// Files that can't sync have their own screen: each name, its folder and why, readable, with Try again.
func TestProblemsScreen(t *testing.T) {
	fg := fakegraph.New()
	fg.Start()
	defer fg.Close()
	drive := t.TempDir()
	device.DrivesHook = func() []device.Drive {
		return []device.Drive{{Path: drive, Label: "SD", FS: "exfat", Free: 1e10, Total: 2e10}}
	}
	defer func() { device.DrivesHook = nil }()
	a, err := app.New(app.Options{Dir: t.TempDir(), ClientID: "c", Authority: fg.URL(), Graph: fg.URL() + "/v1.0", NoMount: true,
		PollEvery: 100 * time.Millisecond, Logf: t.Logf, StatsURL: "-", MountRoot: func(string) string { return drive }})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.Start(ctx)
	a.SetStorageDrive(drive)
	a.StartSignIn("onedrive")
	waitUntil(t, "sign-in", func() bool { s := a.Snapshot(); return s.SignIn != nil && s.SignIn.State == "done" })
	acct := a.Snapshot().Accounts[0].ID
	a.CancelSignIn()
	bk := filepath.Join(drive, "Projects")
	dir := filepath.Join(bk, "A nice ride_[ProjectData]")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "TrapSoul-Melodic 1 Cmaj 130?.WAV"), []byte("x"), 0o644)
	os.MkdirAll(filepath.Join(bk, "Vocals."), 0o755)
	os.WriteFile(filepath.Join(bk, "Vocals.", "take 1.wav"), []byte("v"), 0o644)
	os.WriteFile(filepath.Join(dir, "ok.WAV"), []byte("y"), 0o644)
	if err := a.AddWorkingFolder(acct, bk, vault.KindBackup); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "a problem", func() bool { r := a.Snapshot().Roots; return len(r) == 1 && r[0].Status.Problems == 2 })
	u := New(a, "1.0")
	u.mu.Lock()
	u.Push(&problemsScreen{id: a.Snapshot().Roots[0].ID})
	u.mu.Unlock()
	b := u.Render()
	if s := os.Getenv("SHOTS"); s != "" {
		os.WriteFile(filepath.Join(s, "20-problems.png"), b, 0o644)
	}
	pf := a.Snapshot().Roots[0].ProblemFiles
	if len(pf) != 2 || !strings.HasSuffix(pf[0].Path, "130?.WAV") || !strings.Contains(pf[0].Why, "it has a ? in it") {
		t.Fatalf("problems: %+v", pf)
	}
	tap(u, 28+180, 800-64) // Try again: no harm for a bad name (it stays until renamed)
}
