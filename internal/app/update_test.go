package app

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/andrewjoncas/mpccloudsync/internal/fakegraph"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"1.0.1", "1.0.0", true}, {"1.0.0", "1.0.1", false}, {"1.10.0", "1.9.9", true}, {"1.1", "1.0.9", true},
		{"1.0.0", "1.0.0", false}, {"v1.2.0", "1.1.9", true}, {"1.2.0-beta", "1.1.0", true}, {"1.0", "1.0.0", false}} {
		if got := newer(c.a, c.b); got != c.want {
			t.Errorf("newer(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

// The check finds a newer version and the notices meant for this one, says nothing when up to date, and stops
// asking when turned off.
func TestUpdateCheck(t *testing.T) {
	var hits atomic.Int32
	body := atomic.Value{}
	body.Store(`{"version":"1.2.0","message":"Faster uploads.","notices":[{"text":"For 1.0.x","before":"1.1.0"},{"text":"For everyone"},{"text":"Old only","before":"1.0.0"}]}`)
	var agent atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		agent.Store(r.UserAgent())
		w.Write([]byte(body.Load().(string)))
	}))
	defer srv.Close()
	fg := fakegraph.New()
	fg.Start()
	defer fg.Close()
	a, err := New(Options{Dir: t.TempDir(), ClientID: "t", Authority: fg.URL(), Graph: fg.URL() + "/v1.0", NoMount: true, Logf: t.Logf,
		Version: "1.0.1", UpdateURL: srv.URL, UpdateFirst: time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "first check", func() bool { return !a.Snapshot().Update.CheckedAt.IsZero() })
	u := a.Snapshot().Update
	if !u.On || u.Newer != "1.2.0" || u.Message != "Faster uploads." || u.Current != "1.0.1" {
		t.Fatalf("update: %+v", u)
	}
	if len(u.Notices) != 2 || u.Notices[0] != "For 1.0.x" || u.Notices[1] != "For everyone" {
		t.Fatalf("notices: %q", u.Notices)
	}
	if agent.Load() != "MPCCloudSync/1.0.1" {
		t.Fatalf("user agent %v", agent.Load())
	}

	// off: nothing shown, nothing asked, and it stays off after a restart
	if err := a.SetCheckUpdates(false); err != nil {
		t.Fatal(err)
	}
	if u := a.Snapshot().Update; u.On || u.Newer != "" {
		t.Fatalf("off: %+v", u)
	}
	b, err := New(Options{Dir: a.opt.Dir, NoMount: true, Logf: t.Logf, Version: "1.0.1", UpdateURL: srv.URL, UpdateFirst: time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	if b.Snapshot().Update.On {
		t.Fatal("the setting didn't stick")
	}
	n := hits.Load()
	b.Start(ctx)
	time.Sleep(100 * time.Millisecond)
	if hits.Load() != n {
		t.Fatal("checked while off")
	}

	// back on: checks at once; up to date shows nothing
	body.Store(`{"version":"1.0.1"}`)
	if err := b.SetCheckUpdates(true); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "check after turning on", func() bool { return hits.Load() > n })
	waitFor(t, "result", func() bool { u := b.Snapshot().Update; return u.On && !u.CheckedAt.IsZero() })
	if u := b.Snapshot().Update; u.Newer != "" || len(u.Notices) != 0 {
		t.Fatalf("up to date: %+v", u)
	}
}
