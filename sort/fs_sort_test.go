package mediasort

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"
)

func TestMoveReportsRenameFailure(t *testing.T) {
	dir := t.TempDir()
	err := move(filepath.Join(dir, "missing.mkv"), filepath.Join(dir, "destination.mkv"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("move error = %v, want %v", err, fs.ErrNotExist)
	}
}
