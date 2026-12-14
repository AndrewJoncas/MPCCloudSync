package onedrive

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Uploads keeps the addresses of unfinished upload sessions in a file, so an upload cut off by a restart or a
// dropped connection carries on where it stopped instead of starting over. Starting over isn't only slower: an
// unfinished session holds the file's name in OneDrive ("A file with the same name is currently being uploaded")
// until it expires, so a fresh session for the same name fails.
type Uploads struct {
	File string

	mu     sync.Mutex
	m      map[string]savedUpload
	loaded bool
}

type savedUpload struct {
	URL     string    `json:"url"`
	Size    int64     `json:"size"`
	MTime   int64     `json:"mtime"` // UnixNano of the file's modification time
	IfMatch string    `json:"ifMatch,omitempty"`
	Expires time.Time `json:"expires,omitempty"`
}

func uploadKey(parentID, name, existingID string) string {
	if existingID != "" {
		return "item:" + existingID
	}
	return parentID + "/" + strings.ToLower(name)
}

func (u *Uploads) load() {
	if u.loaded {
		return
	}
	u.loaded = true
	u.m = map[string]savedUpload{}
	if b, err := os.ReadFile(u.File); err == nil {
		json.Unmarshal(b, &u.m)
	}
	now := time.Now()
	for k, s := range u.m {
		if !s.Expires.IsZero() && now.After(s.Expires) {
			delete(u.m, k)
		}
	}
}

func (u *Uploads) save() {
	if u.File == "" {
		return
	}
	if len(u.m) == 0 {
		os.Remove(u.File)
		return
	}
	b, err := json.Marshal(u.m)
	if err != nil {
		return
	}
	os.MkdirAll(filepath.Dir(u.File), 0o700)
	tmp := u.File + ".new"
	if os.WriteFile(tmp, b, 0o600) == nil {
		os.Rename(tmp, u.File)
	}
}

func (u *Uploads) get(key string) (savedUpload, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.load()
	s, ok := u.m[key]
	if ok && !s.Expires.IsZero() && time.Now().After(s.Expires) {
		delete(u.m, key)
		u.save()
		return savedUpload{}, false
	}
	return s, ok
}

func (u *Uploads) put(key string, s savedUpload) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.load()
	u.m[key] = s
	u.save()
}

func (u *Uploads) del(key string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.load()
	if _, ok := u.m[key]; ok {
		delete(u.m, key)
		u.save()
	}
}

// Len is the number of unfinished uploads kept.
func (u *Uploads) Len() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.load()
	return len(u.m)
}

// resumeAt asks an upload session where to carry on. ok is false when the session is gone.
func (c *Client) resumeAt(ctx context.Context, sessURL string, size int64) (int64, bool) {
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, "GET", sessURL, nil)
	if err != nil {
		return 0, false
	}
	resp, err := c.bulk().Do(req)
	if err != nil {
		return 0, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, false
	}
	var st struct {
		Next []string `json:"nextExpectedRanges"`
	}
	if json.NewDecoder(resp.Body).Decode(&st) != nil || len(st.Next) == 0 {
		return 0, false
	}
	off, err := strconv.ParseInt(strings.SplitN(st.Next[0], "-", 2)[0], 10, 64)
	if err != nil || off < 0 || off > size {
		return 0, false
	}
	return off, true
}

// cancelUpload ends an upload session, which frees the file's name in OneDrive.
func (c *Client) cancelUpload(sessURL string) {
	cctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(cctx, "DELETE", sessURL, nil)
	if resp, err := c.bulk().Do(req); err == nil {
		resp.Body.Close()
	}
}
