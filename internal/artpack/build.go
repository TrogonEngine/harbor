// Package artpack stores Harbor's artwork in independent Trogon packs.
package artpack

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/trogonengine/trogon/content/assets/pak"
	"github.com/trogonengine/trogon/foundation/core/contracts/assets"
)

// Keep a model and all its maps together. Changes to one feature leave
// the other files byte-identical, including their path indexes.
func feature(name string) string {
	switch path.Dir(name) {
	case "art":
		if path.Ext(name) == ".png" {
			return "atlases"
		}
	case "art/scans":
		if path.Ext(name) == ".jpg" {
			return "surfaces"
		}
	case "art/quay":
		if ext := path.Ext(name); ext != ".mesh" && ext != ".tex" {
			return ""
		}
		model, _, _ := strings.Cut(strings.TrimSuffix(path.Base(name), path.Ext(name)), "-")
		switch model {
		case "cormorant", "creel", "canoa", "costao", "recife", "laje", "salsa", "leque", "clusia":
			return "coast"
		case "amendoeira", "anturio", "bastao", "bromelia", "copa", "coqueiro", "faial",
			"florada", "folhas", "granito", "guaimbe", "ipe", "jacaranda", "mangueira",
			"maranta", "ramo", "silvestre":
			return "garden"
		case "abacaxi", "bananas", "broa", "cattleya", "falena", "folhados", "girassois",
			"hortensia", "maca", "margaridas", "orange", "pao", "peonias", "pera", "pintada",
			"regador", "uvas":
			return "market"
		case "atlas", "balcao", "barro", "bica", "bilha", "bule", "cafeteira", "caravela",
			"casquinhas", "galo", "gelados", "gelosia", "globo", "gradil", "jarra", "limoeiro",
			"moinho", "nata", "pilastra", "portada", "relogio", "sino", "taca", "travessa":
			return "village"
		default:
			return "quay"
		}
	}
	return ""
}

// Write builds one pack at a time in the exporter's private staging
// directory. The source is rooted at game/.
func Write(src fs.FS, dir string) error {
	groups := make(map[string][]string)
	for _, folder := range []string{"art", "art/quay", "art/scans"} {
		files, err := fs.ReadDir(src, folder)
		if err != nil {
			return err
		}
		for _, file := range files {
			name := path.Join(folder, file.Name())
			group := feature(name)
			if group == "" {
				continue
			}
			info, err := file.Info()
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() || info.Size() > limits.MaxEntryBytes {
				return fmt.Errorf("expected a regular art file up to %d bytes: %s", limits.MaxEntryBytes, name)
			}
			groups[group] = append(groups[group], name)
		}
	}
	for _, group := range features {
		if err := writePack(src, dir, group, groups[group]); err != nil {
			return fmt.Errorf("%s.pak: %w", group, err)
		}
	}
	// Check the final sizes, indexes and path mappings against the player's
	// limits before a ZIP can be published.
	lib, err := Open(dir)
	if err != nil {
		return err
	}
	return lib.Close()
}

func writePack(src fs.FS, dir, group string, names []string) error {
	if len(names) == 0 || len(names)+1 > limits.MaxEntries {
		return fmt.Errorf("unexpected file count %d", len(names))
	}
	index := make(map[string]assets.GUID, len(names))
	entries := make([]pak.Entry, 0, len(names)+1)
	var size int64
	for _, name := range names {
		entry, err := bakeEntry(src, name)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		size += int64(len(entry.Data))
		if size > limits.MaxFileBytes {
			return fmt.Errorf("art exceeds %d bytes", limits.MaxFileBytes)
		}
		index[name] = entry.GUID
		entries = append(entries, entry)
	}
	data, err := json.Marshal(index, json.Deterministic(true))
	if err != nil {
		return err
	}
	id := indexID(group)
	entries = append(entries, pak.Entry{GUID: id, Data: assets.EncodeBlob(id, data)})
	f, err := os.OpenFile(filepath.Join(dir, group+".pak"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	if err := pak.Write(f, entries); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func bakeEntry(src fs.FS, name string) (pak.Entry, error) {
	data, err := fs.ReadFile(src, name)
	if err != nil {
		return pak.Entry{}, err
	}
	switch path.Ext(name) {
	case ".png", ".jpg":
		if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
			return pak.Entry{}, err
		}
		id := assets.DeriveGUID(assets.GUID{}, assets.KindBlob, "harbor/"+name)
		return pak.Entry{GUID: id, Data: assets.EncodeBlob(id, data)}, nil
	default:
		// Preserve the original bake GUID, vertices, GPU blocks and mip chains.
		id, a, err := assets.Decode(data, assets.DefaultLimits())
		if err != nil {
			return pak.Entry{}, err
		}
		if path.Ext(name) == ".mesh" && a.Kind() != assets.KindMesh ||
			path.Ext(name) == ".tex" && a.Kind() != assets.KindTexture {
			return pak.Entry{}, fmt.Errorf("unexpected baked kind %s", a.Kind())
		}
		return pak.Entry{GUID: id, Data: data}, nil
	}
}
