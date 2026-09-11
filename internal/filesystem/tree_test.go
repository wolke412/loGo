package filesystem

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCreateLogPath(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, time.September, 11, 12, 0, 0, 0, time.UTC)

	path, err := createLogPath(root, now)
	if err != nil {
		t.Fatalf("createLogPath() error = %v", err)
	}

	want := filepath.Join(root, "2026", "09", "11.txt")
	if path != want {
		t.Fatalf("path = %q, want %q", path, want)
	}
	if info, err := os.Stat(filepath.Dir(path)); err != nil || !info.IsDir() {
		t.Fatalf("dated directory was not created: %v", err)
	}
}

func TestCreateLogPathReturnsDirectoryError(t *testing.T) {
	root := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(root, nil, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := createLogPath(root, time.Now()); err == nil {
		t.Fatal("createLogPath() error = nil, want an error")
	}
}

func TestDailyLogOpenReplacesCurrentFile(t *testing.T) {
	var daily DailyLog
	root := t.TempDir()
	var opened io.Writer

	if err := daily.Open(root, func(writer io.Writer) { opened = writer }); err != nil {
		t.Fatalf("first Open() error = %v", err)
	}
	if opened != daily.current {
		t.Fatal("Open() did not pass the current file to the callback")
	}
	previous := daily.current

	if err := daily.Open(root, func(io.Writer) {}); err != nil {
		t.Fatalf("second Open() error = %v", err)
	}
	t.Cleanup(func() { daily.Close() })

	if previous == daily.current {
		t.Fatal("Open() did not replace the current file")
	}
	if _, err := previous.Write(nil); err == nil {
		t.Fatal("previous file is still open")
	}
	if _, err := os.Stat(daily.current.Name()); err != nil {
		t.Fatalf("opened log file does not exist: %v", err)
	}
}
