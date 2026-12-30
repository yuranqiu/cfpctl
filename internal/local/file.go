// Package local handles atomic writes to user configuration and cache files.
package local

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
)

// Replace rejects concurrent edits to a file loaded earlier. Locks are released
// by the OS even if the process exits before the rename.
func Replace(path string, before, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	guard, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer guard.Close()
	if err := lock(guard); err != nil {
		return err
	}
	current, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if !bytes.Equal(before, current) {
		return errors.New("file was changed by another process; reload and retry")
	}
	f, err := os.CreateTemp(dir, ".cfpctl-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
