// Package save keeps values as JSON files in one directory.
package save

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Dir is a directory of saved values.
type Dir string

func (d Dir) path(name string) string { return filepath.Join(string(d), name+".json") }

// Write saves a value under a name, whole or not at all.
func (d Dir) Write(name string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(string(d), 0o700); err != nil {
		return err
	}
	partial := d.path(name) + ".partial"
	if err := os.WriteFile(partial, data, 0o600); err != nil {
		return err
	}
	return os.Rename(partial, d.path(name))
}

// Read loads a name into value, and reports whether it was saved.
func (d Dir) Read(name string, value any) (bool, error) {
	data, err := os.ReadFile(d.path(name))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal(data, value)
}
