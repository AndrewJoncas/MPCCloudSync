package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// DefaultUpdateURL is where the newest version is published (docs/latest.json on the website).
const DefaultUpdateURL = "https://mpccloudsync.joncas.me/latest.json"

// Latest is docs/latest.json: the newest version, what's new in it, and notices for older installs.
type Latest struct {
	Version string   `json:"version"`
	Message string   `json:"message,omitempty"`
	Notices []Notice `json:"notices,omitempty"`
}

// Notice is a message for installs older than Before (every install when Before is empty).
type Notice struct {
	Text   string `json:"text"`
	Before string `json:"before,omitempty"`
}

// UpdateView is what the UI shows about updates.
type UpdateView struct {
	On        bool      // checking is on (the default)
	Current   string    // this build's version
	Newer     string    // a newer version, when there is one
	Message   string    // what's new in it
	Notices   []string  // notices for this version
	CheckedAt time.Time // last successful check
}

// SetCheckUpdates turns the update check on or off (on by default).
func (a *App) SetCheckUpdates(on bool) error {
	a.mu.Lock()
	a.cfg.NoUpdateCheck = !on
	if !on {
		a.latest = nil
	}
	err := a.saveConfig()
	a.mu.Unlock()
	if on {
		select {
		case a.updWake <- struct{}{}:
		default:
		}
	}
	a.notify()
	return err
}

func (a *App) updateView() *UpdateView {
	v := &UpdateView{On: !a.cfg.NoUpdateCheck, Current: a.opt.Version, CheckedAt: a.checkedAt}
	if l := a.latest; l != nil && v.On {
		if newer(l.Version, a.opt.Version) {
			v.Newer, v.Message = l.Version, l.Message
		}
		for _, n := range l.Notices {
			if n.Text != "" && (n.Before == "" || newer(n.Before, a.opt.Version)) {
				v.Notices = append(v.Notices, n.Text)
			}
		}
	}
	return v
}

// checkUpdates runs for the life of the app: a first check soon after start, then once a day (sooner after a
// failure, at once when the setting is turned back on).
func (a *App) checkUpdates(ctx context.Context) {
	url := a.opt.UpdateURL
	if url == "" {
		url = DefaultUpdateURL
	}
	wait := a.opt.UpdateFirst
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		case <-a.updWake:
		}
		a.mu.Lock()
		off := a.cfg.NoUpdateCheck
		a.mu.Unlock()
		if off {
			wait = 24 * time.Hour
			continue
		}
		l, err := a.fetchLatest(ctx, url)
		if err != nil {
			a.logf("update check: %v", err)
			wait = 30 * time.Minute
			continue
		}
		a.mu.Lock()
		a.latest, a.checkedAt = l, time.Now()
		a.mu.Unlock()
		if newer(l.Version, a.opt.Version) {
			a.logf("update: %s is available (this is %s)", l.Version, a.opt.Version)
		}
		a.notify()
		wait = 24 * time.Hour
	}
}

func (a *App) fetchLatest(ctx context.Context, url string) (*Latest, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MPCCloudSync/"+a.opt.Version)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	var l Latest
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&l); err != nil {
		return nil, err
	}
	if l.Version == "" {
		return nil, fmt.Errorf("%s: no version", url)
	}
	return &l, nil
}

// newer: is version a later than b? Dotted numbers ("1.10.0" > "1.9.2"); anything after a "-" is ignored.
func newer(a, b string) bool {
	pa, pb := parts(a), parts(b)
	for i := 0; i < max(len(pa), len(pb)); i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func parts(v string) []int {
	v, _, _ = strings.Cut(strings.TrimPrefix(strings.TrimSpace(v), "v"), "-")
	var out []int
	for _, f := range strings.Split(v, ".") {
		n, err := strconv.Atoi(f)
		if err != nil {
			return out
		}
		out = append(out, n)
	}
	return out
}
