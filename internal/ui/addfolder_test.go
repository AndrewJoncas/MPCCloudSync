package ui

import (
	"testing"

	"github.com/andrewjoncas/mpccloudsync/internal/app"
)

// + MPC folder with two accounts asks which one before anything else, and the folder chooser then belongs to it; with
// one account it goes straight to the folders.
func TestAddMPCFolderAsksWhichAccount(t *testing.T) {
	a, err := app.New(app.Options{Dir: t.TempDir(), ClientID: "c", NoMount: true})
	if err != nil {
		t.Fatal(err)
	}
	u := New(a, "test")
	two := &app.Snapshot{Accounts: []app.AccountView{
		{ID: "gd-1", Label: "Google Drive", Provider: "gdrive"},
		{ID: "od-1", Label: "OneDrive - Joncas.Net", Provider: "onedrive"},
	}}
	u.mu.Lock()
	u.startAddMPC(two)
	pick, ok := u.top().(*accountPickScreen)
	u.mu.Unlock()
	if !ok {
		t.Fatalf("two accounts: first screen %T", u.top())
	}
	u.mu.Lock()
	pick.then("od-1", "OneDrive - Joncas.Net")
	lb, ok := u.top().(*localBrowseScreen)
	u.mu.Unlock()
	if !ok || lb.acct != "od-1" || lb.Title() != "Choose an MPC folder for OneDrive - Joncas.Net" {
		t.Fatalf("after picking: %T %+v", u.top(), lb)
	}

	u.mu.Lock()
	u.Home()
	u.startAddMPC(&app.Snapshot{Accounts: two.Accounts[:1]})
	_, ok = u.top().(*localBrowseScreen)
	u.mu.Unlock()
	if !ok {
		t.Fatalf("one account: %T", u.top())
	}
}
