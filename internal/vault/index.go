package vault

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Entry is what the vault knows about one file or folder, keyed by its path relative to the root ("" is the root).
type Entry struct {
	Dir   bool      `json:"d,omitempty"`
	RID   string    `json:"rid,omitempty"`  // remote item id; "" = not in the cloud yet
	ETag  string    `json:"etag,omitempty"` // the remote version this entry is based on
	Hash  string    `json:"hash,omitempty"` // remote content hash for that version
	Size  int64     `json:"size,omitempty"`
	MTime time.Time `json:"mtime"`
	Local bool      `json:"local,omitempty"` // the content is on the MPC
	Dirty bool      `json:"dirty,omitempty"` // the local content has to be uploaded
	Moved bool      `json:"moved,omitempty"` // renamed or moved here; the cloud copy still has the old name
	Stale bool      `json:"stale,omitempty"` // the local copy is older than the cloud's: fetch again on next open
	Pin   bool      `json:"pin,omitempty"`   // always keep on the MPC
	// Local file's size and time when it last matched the cloud (backup roots: detects changes made while not watching).
	LSize  int64     `json:"lsize,omitempty"`
	LMTime time.Time `json:"lmtime"`
	Access time.Time `json:"access"`
	Err    string    `json:"err,omitempty"` // why it can't be uploaded (shown on the tile)
	ino    uint64
}

// Tombstone is a cloud item to delete.
type Tombstone struct {
	RID  string `json:"rid"`
	ETag string `json:"etag,omitempty"`
	Path string `json:"path"`
}

// index holds the entries with lookups by remote id and by folder.
type index struct {
	RootRID string            `json:"root_rid"`
	Entries map[string]*Entry `json:"entries"`
	Tomb    []Tombstone       `json:"tomb,omitempty"`

	byRID   map[string]string
	kids    map[string]map[string]bool
	nextIno uint64
}

func newIndex() *index {
	ix := &index{Entries: map[string]*Entry{}}
	ix.rebuild()
	return ix
}

func (ix *index) rebuild() {
	ix.byRID = map[string]string{}
	ix.kids = map[string]map[string]bool{}
	if ix.Entries == nil {
		ix.Entries = map[string]*Entry{}
	}
	if ix.Entries[""] == nil {
		ix.Entries[""] = &Entry{Dir: true}
	}
	ix.Entries[""].Dir = true
	ix.Entries[""].RID = ix.RootRID
	ix.nextIno = 1
	keys := make([]string, 0, len(ix.Entries))
	for p := range ix.Entries {
		keys = append(keys, p)
	}
	sort.Strings(keys)
	for _, p := range keys {
		e := ix.Entries[p]
		ix.nextIno++
		e.ino = ix.nextIno
		if e.RID != "" {
			ix.byRID[e.RID] = p
		}
		if p != "" {
			ix.link(p)
		}
	}
	// Parents a crash left out.
	for _, p := range keys {
		for d := parentOf(p); d != ""; d = parentOf(d) {
			if ix.Entries[d] == nil {
				ix.put(d, &Entry{Dir: true, MTime: time.Now()})
			}
		}
	}
}

func parentOf(p string) string {
	d := path.Dir(p)
	if d == "." || d == "/" {
		return ""
	}
	return d
}

func baseOf(p string) string { return path.Base(p) }

func join(dir, name string) string {
	if dir == "" {
		return name
	}
	return dir + "/" + name
}

func (ix *index) link(p string) {
	d := parentOf(p)
	if ix.kids[d] == nil {
		ix.kids[d] = map[string]bool{}
	}
	ix.kids[d][baseOf(p)] = true
}

func (ix *index) unlink(p string) {
	d := parentOf(p)
	if k := ix.kids[d]; k != nil {
		delete(k, baseOf(p))
	}
}

func (ix *index) get(p string) *Entry { return ix.Entries[p] }

func (ix *index) put(p string, e *Entry) {
	if old := ix.Entries[p]; old != nil && old.RID != "" && old.RID != e.RID {
		delete(ix.byRID, old.RID)
	}
	if e.ino == 0 {
		ix.nextIno++
		e.ino = ix.nextIno
	}
	ix.Entries[p] = e
	if e.RID != "" {
		ix.byRID[e.RID] = p
	}
	if p != "" {
		ix.link(p)
	}
}

func (ix *index) setRID(p, rid string) {
	e := ix.Entries[p]
	if e == nil {
		return
	}
	if e.RID != "" {
		delete(ix.byRID, e.RID)
	}
	e.RID = rid
	if rid != "" {
		ix.byRID[rid] = p
	}
	if p == "" {
		ix.RootRID = rid
	}
}

// del removes p and everything under it.
func (ix *index) del(p string) {
	for name := range ix.kids[p] {
		ix.del(join(p, name))
	}
	delete(ix.kids, p)
	if e := ix.Entries[p]; e != nil && e.RID != "" {
		delete(ix.byRID, e.RID)
	}
	delete(ix.Entries, p)
	ix.unlink(p)
}

// move renames p (and everything under it) to q. q must be free.
func (ix *index) move(p, q string) {
	var paths []string
	for k := range ix.Entries {
		if k == p || strings.HasPrefix(k, p+"/") {
			paths = append(paths, k)
		}
	}
	sort.Strings(paths)
	moved := map[string]*Entry{}
	for _, k := range paths {
		moved[q+strings.TrimPrefix(k, p)] = ix.Entries[k]
	}
	for _, k := range paths {
		if e := ix.Entries[k]; e.RID != "" {
			delete(ix.byRID, e.RID)
		}
		delete(ix.Entries, k)
		delete(ix.kids, k)
		ix.unlink(k)
	}
	keys := make([]string, 0, len(moved))
	for k := range moved {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		ix.put(k, moved[k])
	}
}

// children of dir p, sorted.
func (ix *index) children(p string) []string {
	var out []string
	for name := range ix.kids[p] {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// pathOfRID returns the path for a remote id.
func (ix *index) pathOfRID(rid string) (string, bool) {
	if rid != "" && rid == ix.RootRID {
		return "", true
	}
	p, ok := ix.byRID[rid]
	return p, ok
}

func loadIndex(file string) (*index, error) {
	b, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return newIndex(), nil
	}
	if err != nil {
		return nil, err
	}
	ix := &index{}
	if err := json.Unmarshal(b, ix); err != nil {
		return nil, err
	}
	ix.rebuild()
	return ix, nil
}

func (ix *index) save(file string) error {
	b, err := json.Marshal(ix)
	if err != nil {
		return err
	}
	return writeFileAtomic(file, b, 0o600)
}

func writeFileAtomic(file string, b []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	tmp := file + ".new"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}
