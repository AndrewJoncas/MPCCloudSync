package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andrewjoncas/mpccloudsync/internal/app"
	"github.com/andrewjoncas/mpccloudsync/internal/vault"
)

// Every screen with the longest content it can get (names, paths, errors, counts), drawn from a made-up snapshot,
// so collisions show up in the pictures: STRESS=/tmp/stress go test -run TestStress ./internal/ui/
func TestStress(t *testing.T) {
	out := os.Getenv("STRESS")
	if out == "" {
		t.Skip("set STRESS to a folder for the pictures")
	}
	a, err := app.New(app.Options{Dir: t.TempDir(), ClientID: "c", NoMount: true})
	if err != nil {
		t.Fatal(err)
	}
	u := New(a, "1.2.15")
	long := "Andrew's Extremely Long Sample Library Folder Name 2026"
	accts := []app.AccountView{
		{ID: "od-1", Label: "OneDrive - joncas-music-production-studio.onmicrosoft.com", Email: "andrew.joncas.music.production@joncas-music-production-studio.onmicrosoft.com", Provider: "onedrive", DriveType: "business", State: "signin", Detail: "Sign in again", Used: 912e9, Total: 1e12, Folders: 3},
		{ID: "gd-1", Label: "Google Drive", Email: "a.very.long.google.address.for.testing@gmail.com", Provider: "gdrive", State: "ok", Used: 14e9, Total: 15e9, Folders: 2},
		{ID: "od-2", Label: "OneDrive", Email: "andrew@outlook.com", Provider: "onedrive", State: "offline", Used: 1, Total: 5e9},
		{ID: "od-3", Label: "OneDrive - school.edu", Email: "student@school.edu", Provider: "onedrive", State: "ok", Used: 1, Total: 5e9},
	}
	tr := []vault.Progress{{Path: "Kits/" + long + ".wav", Done: 40 << 20, Total: 100 << 20, Up: true}, {Path: "b.wav", Done: 1, Total: 10, Up: false}}
	pf := []vault.ProblemFile{
		{Path: strings.Repeat("Deep Folder/", 6) + "TrapSoul-Melodic 1 Cmaj 130 BPM Final Mix Version 12 (copy) (copy)?.WAV", Why: vault.NameNotAllowed + `: it contains "?"`},
		{Path: "Vocals.", Why: vault.NameNotAllowed + ": it ends with a period", Dir: true},
		{Path: "a/b.wav", Why: "The upload failed 3 times in a row.", Tech: "HTTP 507 quotaLimitReached: Insufficient Space Available " + strings.Repeat("x", 80)},
		{Path: "c.wav", Why: "The upload failed 3 times in a row."},
		{Path: "d.wav", Why: "A file with this name is already in the cloud."},
	}
	root := func(id, kind, state string) app.RootView {
		return app.RootView{ID: id, Kind: kind, Label: long, Account: "od-1", AccountLabel: accts[0].Label,
			RemotePath: "/Documents/MPCCloudSync/MPC Live III Studio B Main Unit/" + long, Where: "MPC ONE SD › Projects › " + long,
			FreeUpDays: -1, ProblemFiles: pf, LeftFiles: pf[:2],
			Status: vault.Status{State: state, Detail: "Can't find this folder in the cloud. Nothing was uploaded. Cloud Sync tries again in a minute, or tap Sync now.",
				Tech:  "not found: HTTP 404 notFound: File not found: 0AH6OQbi0qhk5Uk9PVA. " + strings.Repeat("x", 120),
				Files: 1234567, Folders: 4567, LocalFiles: 1234000, CloudOnly: 567, LocalBytes: 4e12, AllBytes: 5e12, Pending: 7948, Problems: 12345, Left: 9876,
				Transfers: tr, LastSync: time.Now().Add(-3 * time.Hour)}}
	}
	roots := []app.RootView{
		root("r1", string(vault.KindCloudBacked), "error"), root("r2", string(vault.KindBackup), "syncing"),
		root("r3", string(vault.KindCloud), "offline"), root("r4", string(vault.KindCloudBacked), "signin"),
		root("r5", string(vault.KindBackup), "paused"), root("r6", string(vault.KindCloud), "ok"),
	}
	r7 := root("r7", string(vault.KindCloudBacked), "ok")
	r7.ProblemFiles = pf[2:]
	roots = append(roots, r7)
	roots[1].Problem = "Folders on the MPC's internal drive aren't supported."
	var acts []vault.Event
	for i := 0; i < 20; i++ {
		acts = append(acts, vault.Event{Time: time.Now(), Root: "r1", Kind: "conflict", Path: "Projects/" + long + "/" + long + ".xpj",
			Text: "The cloud copy was changed somewhere else. It was kept, and the MPC's version uploads as a conflict copy the next time it changes.", Bytes: 123456789})
	}
	s := app.Snapshot{Accounts: accts, Roots: roots, Activity: acts, DeviceName: "MPC Live III Studio B Main Unit", FreeUpDays: 3650, ClientIDSet: true,
		Update: &app.UpdateView{On: true, Current: "1.2.15", Newer: "1.10.100", CanUpdate: true, Message: strings.Repeat("A long message about what's new. ", 6), CheckErr: "Couldn't reach mpccloudsync.joncas.me. Check that the MPC is connected to the internet."},
		SignIn: &app.SignInView{Code: "ABCD-EFGH-IJKL", URL: "https://www.microsoft.com/link/devicelogin", Provider: "onedrive", State: "error", Err: "Microsoft didn't allow the sign in. Details: " + strings.Repeat("AADSTS50020 ", 12), ExpiresIn: 14 * time.Minute}}
	shots := []struct {
		name string
		sc   Screen
	}{
		{"home", nil}, {"account", &accountScreen{id: "od-1"}}, {"folder-error", &folderScreen{id: "r1"}}, {"folder-backup", &folderScreen{id: "r2"}},
		{"folder-cloud", &folderScreen{id: "r3"}}, {"folder-signin", &folderScreen{id: "r4"}}, {"problems", &problemsScreen{id: "r1"}}, {"problems-tech", &problemsScreen{id: "r7"}},
		{"history", &activityScreen{root: "r1", label: long}}, {"event", &eventScreen{e: vault.Event{Time: time.Now().Add(-90 * time.Second), Root: "r1", Kind: "error",
			Path: "Projects/" + long + "_[ProjectData]/" + long + " Final Mix Version 12 (copy).WAV",
			Text: "Download failed. Open the file to try again. Details: HTTP 503 serviceNotAvailable: " + strings.Repeat("The service is temporarily unavailable. ", 5), Bytes: 4397096}, label: long}}, {"activity", &activityScreen{}}, {"settings", &settingsScreen{}},
		{"workmode", &workModeScreen{local: "/media/SD/" + long, acct: "od-1", label: accts[0].Label}}, {"signin", &signInScreen{provider: "onedrive", started: true}},
		{"provider", &providerScreen{}}, {"update", &updateScreen{}}, {"days", &daysScreen{title: "Free up after for " + long, cur: 3650, allowDefault: true}},
	}
	shots = append(shots, struct {
		name string
		sc   Screen
	}{"toast", &problemsScreen{id: "r1"}}, struct {
		name string
		sc   Screen
	}{"fail", &problemsScreen{id: "r1"}})
	for _, sh := range shots {
		u.mu.Lock()
		u.Home()
		if sh.sc != nil {
			u.Push(sh.sc)
		}
		switch sh.name {
		case "toast":
			u.Toast("Stopped syncing 12,345 files.")
		case "fail":
			u.Fail(errors.New("Couldn't download Kick.wav. Check that the MPC is connected to the internet. Details: dial tcp: i/o timeout"))
		}
		b := u.renderLocked(&s)
		u.toast, u.modal = "", nil
		u.mu.Unlock()
		os.WriteFile(filepath.Join(out, sh.name+".png"), b, 0o644)
	}
}
