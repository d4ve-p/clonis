package backup

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d4ve-p/clonis/internal/database"
)

func TestCreateArchiveSanitizesPaths(t *testing.T) {
	root := t.TempDir()
	t.Setenv("ROOT_FOLDER", root)

	subDir := filepath.Join(root, "app", "data")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	filePath := filepath.Join(subDir, "hello.txt")
	if err := os.WriteFile(filePath, []byte("world"), 0o644); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(t.TempDir(), "test.zip")
	if err := CreateArchive(dest, []database.Path{{Path: filepath.Join(root, "app"), Type: "folder"}}); err != nil {
		t.Fatalf("CreateArchive failed: %v", err)
	}

	zr, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatalf("failed to open created zip: %v", err)
	}
	defer zr.Close()

	foundFile := false
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "/") || strings.Contains(f.Name, "\\") || strings.Contains(f.Name, "..") {
			t.Fatalf("unsafe zip entry name: %q", f.Name)
		}
		if f.Name == "app/data/hello.txt" {
			foundFile = true
		}
	}
	if !foundFile {
		t.Fatalf("expected app/data/hello.txt in archive")
	}
}

func TestCreateArchiveMissingTargetsReturnsError(t *testing.T) {
	root := t.TempDir()
	t.Setenv("ROOT_FOLDER", root)

	dest := filepath.Join(t.TempDir(), "empty.zip")
	err := CreateArchive(dest, []database.Path{{Path: filepath.Join(root, "does-not-exist"), Type: "folder"}})
	if err == nil {
		t.Fatal("expected error when no target files exist")
	}
}

func TestCreateArchiveRespectsCanceledContext(t *testing.T) {
	root := t.TempDir()
	t.Setenv("ROOT_FOLDER", root)

	filePath := filepath.Join(root, "a.txt")
	if err := os.WriteFile(filePath, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	dest := filepath.Join(t.TempDir(), "canceled.zip")
	err := CreateArchiveWithContext(ctx, dest, []database.Path{{Path: filePath, Type: "file"}})
	if err == nil {
		t.Fatal("expected context cancellation error")
	}
}
