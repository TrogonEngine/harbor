package artpack

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/trogonengine/trogon/content/assets/pak"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
)

var features = [...]string{"atlases", "surfaces", "coast", "garden", "market", "village", "quay"}
var limits = pak.Limits{MaxEntries: 4096, MaxEntryBytes: 64 << 20, MaxFileBytes: 1 << 30}

func indexID(group string) assets.GUID {
	return assets.DeriveGUID(assets.GUID{}, assets.KindBlob, "harbor/"+group+"/index")
}

// Library serves the same relative artwork paths as the embedded player.
// Only the indexes stay in memory. Concurrent reads use the pack's ReaderAt.
type Library struct {
	files   []*os.File
	entries map[string]entry
}

type entry struct {
	reader *pak.Reader
	id     assets.GUID
}

// Open reads the fixed set of packs beside the player. Extra files left by
// previous installs cannot override a shipped asset.
func Open(dir string) (*Library, error) {
	lib := &Library{entries: make(map[string]entry)}
	for _, group := range features {
		filename := filepath.Join(dir, group+".pak")
		if err := lib.mount(filename, group); err != nil {
			lib.Close()
			return nil, fmt.Errorf("load %s: %w", filename, err)
		}
	}
	return lib, nil
}

func (lib *Library) mount(filename, group string) error {
	f, err := os.Open(filename)
	if err != nil {
		return err
	}
	lib.files = append(lib.files, f)
	st, err := f.Stat()
	if err != nil {
		return err
	}
	p, err := pak.Open(f, st.Size(), limits)
	if err != nil {
		return err
	}
	id := indexID(group)
	if size, ok := p.EntrySize(id); !ok || size > 1<<20 {
		return errors.New("missing or oversized art index")
	}
	data, err := (entry{p, id}).blob()
	if err != nil {
		return err
	}
	var index map[string]assets.GUID
	if err := json.Unmarshal(data, &index); err != nil {
		return err
	}
	if len(index) == 0 || len(index)+1 != p.Len() {
		return errors.New("incomplete art index")
	}
	seen := map[assets.GUID]bool{id: true}
	for name, guid := range index {
		if _, ok := p.EntrySize(guid); !ok || seen[guid] || !fs.ValidPath(name) || feature(name) != group {
			return fmt.Errorf("invalid art index entry %q", name)
		}
		seen[guid] = true
		lib.entries[name] = entry{p, guid}
	}
	return nil
}

func (lib *Library) Close() error {
	var err error
	for _, f := range lib.files {
		err = errors.Join(err, f.Close())
	}
	return err
}

func (e entry) blob() ([]byte, error) {
	b, err := e.reader.Read(e.id)
	if err != nil {
		return nil, err
	}
	id, a, err := assets.Decode(b, assets.DefaultLimits())
	if err != nil {
		return nil, err
	}
	blob, ok := a.(*assets.Blob)
	if !ok || id != e.id {
		return nil, fmt.Errorf("expected blob %s", e.id)
	}
	return blob.Data, nil
}

func (lib *Library) ReadFile(name string) ([]byte, error) {
	e, ok := lib.entries[name]
	if !ok {
		return nil, &fs.PathError{Op: "read", Path: name, Err: fs.ErrNotExist}
	}
	var data []byte
	var err error
	switch path.Ext(name) {
	case ".png", ".jpg":
		data, err = e.blob()
	default:
		data, err = e.reader.Read(e.id)
	}
	if err != nil {
		return nil, &fs.PathError{Op: "read", Path: name, Err: err}
	}
	return data, nil
}

// Verify reads every entry only on an explicit package check.
func (lib *Library) Verify() error {
	for name := range lib.entries {
		if _, err := lib.ReadFile(name); err != nil {
			return err
		}
	}
	return nil
}

func (lib *Library) Open(name string) (fs.File, error) {
	data, err := lib.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return &file{bytes.NewReader(data), path.Base(name)}, nil
}

type file struct {
	*bytes.Reader
	name string
}

func (f *file) Stat() (fs.FileInfo, error) { return f, nil }
func (f *file) Close() error               { return nil }
func (f *file) Name() string               { return f.name }
func (f *file) Mode() fs.FileMode          { return 0444 }
func (f *file) ModTime() time.Time         { return time.Time{} }
func (f *file) IsDir() bool                { return false }
func (f *file) Sys() any                   { return nil }
