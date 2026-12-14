package cloud

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Uploads keeps the addresses of unfinished upload sessions in a file, so an upload cut off by a restart or a
// dropped connection carries on where it stopped instead of starting over. With OneDrive, starting over isn't only
// slower: an unfinished session holds the file's name ("A file with the same name is currently being uploaded")
// until it expires, so a fresh session for the same name fails.
type Uploads struct {
	File string

	mu     sync.Mutex
	m      map[string]SavedUpload
	loaded bool
}

// SavedUpload is one unfinished upload: its session address and the version of the file it's for.
type SavedUpload struct {
	URL     string    `json:"url"`
	Size    int64     `json:"size"`
	MTime   int64     `json:"mtime"` // UnixNano of the file's modification time
	IfMatch string    `json:"ifMatch,omitempty"`
	Expires time.Time `json:"expires,omitempty"`
}

// UploadKey names an upload: the file it replaces, or the name in its folder.
func UploadKey(parentID, name, existingID string) string {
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
	u.m = map[string]SavedUpload{}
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

func (u *Uploads) Get(key string) (SavedUpload, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.load()
	s, ok := u.m[key]
	if ok && !s.Expires.IsZero() && time.Now().After(s.Expires) {
		delete(u.m, key)
		u.save()
		return SavedUpload{}, false
	}
	return s, ok
}

func (u *Uploads) Put(key string, s SavedUpload) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.load()
	u.m[key] = s
	u.save()
}

func (u *Uploads) Del(key string) {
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
