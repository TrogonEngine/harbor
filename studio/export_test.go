package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Saving a snapshot must work on a machine with no desktop packager.
func TestStageExport(t *testing.T) {
	dir := t.TempDir()
	b := playerBuild{packager: filepath.Join(dir, "missing.py")}
	path := filepath.Join(dir, "scene.json")
	want := []byte(`{"Hour":17.25}`)
	if err := b.export(t.Context(), path, want); err != nil {
		t.Fatal(err)
	}
	if err := b.export(t.Context(), path, nil); !errors.Is(err, os.ErrExist) {
		t.Fatalf("second export: %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("saved %q, want %q: %v", got, want, err)
	}
}
