package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andrewjoncas/mpccloudsync/internal/app"
	"github.com/andrewjoncas/mpccloudsync/internal/device"
)

// A newer version shows once, on the home screen, only while the page is on screen; Settings says so too.
func TestUpdateNotice(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"version":"1.2.0","message":"Uploads resume after a power cut.","notices":[{"text":"1.0.x: if a cloud-backed folder shows as waiting, open Cloud Sync once.","before":"1.1.0"}]}`))
	}))
	defer srv.Close()
	ssd := filepath.Join(t.TempDir(), "MPC-SSD")
	os.MkdirAll(ssd, 0o755)
	device.DrivesHook = func() []device.Drive {
		return []device.Drive{{Path: ssd, Label: "MPC-SSD", FS: "exfat", Free: 4e11, Total: 5e11}}
	}
	defer func() { device.DrivesHook = nil }()
	a, err := app.New(app.Options{Dir: t.TempDir(), ClientID: "t", NoMount: true, Logf: t.Logf, Version: "1.0.1",
		UpdateURL: srv.URL, StatsURL: "-", UpdateFirst: time.Millisecond, MountRoot: func(string) string { return ssd }})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.SetStorageDrive(ssd); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.Start(ctx)
	waitUntil(t, "update check", func() bool { return a.Snapshot().Update.Newer != "" })
	u := New(a, "1.0.1")
	modal := func() *modal { u.mu.Lock(); defer u.mu.Unlock(); return u.modal }

	u.Render()
	if modal() != nil {
		t.Fatal("notice while nobody is looking")
	}
	u.mu.Lock()
	u.shown = true
	u.mu.Unlock()
	u.Render()
	m := modal()
	if m == nil || m.title != "Update available" || !strings.Contains(m.text, "1.2.0") || !strings.Contains(m.text, "power cut") ||
		!strings.Contains(m.text, "1.0.x:") || !strings.Contains(m.text, "Settings") {
		t.Fatalf("notice: %+v", m)
	}
	if s := os.Getenv("SHOTS"); s != "" {
		os.MkdirAll(s, 0o755)
		os.WriteFile(filepath.Join(s, "13-update-notice.png"), u.Render(), 0o644)
	}
	tap(u, 640, 400) // anywhere closes it... or the button does
	u.mu.Lock()
	u.modal = nil
	u.mu.Unlock()
	u.Render()
	if modal() != nil {
		t.Fatal("shown twice")
	}
	tap(u, 1280-60, 38) // settings
	if topName(u) != "settings" {
		t.Fatalf("settings: %s", topName(u))
	}
	b := u.Render()
	if s := os.Getenv("SHOTS"); s != "" {
		os.WriteFile(filepath.Join(s, "14-settings-update.png"), b, 0o644)
	}
	// the switch turns it off and the notice text goes
	tap(u, 600, 84+24+108*2+48)
	waitUntil(t, "turned off", func() bool { return !a.Snapshot().Update.On })
	if a.Snapshot().Update.Newer != "" {
		t.Fatal("still says there's an update while off")
	}
}
