package browser

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestGetPathDefaultAndSorting(t *testing.T) {
	root := t.TempDir()
	t.Setenv("ROOT_FOLDER", root)

	sub := filepath.Join(root, "alpha")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "z.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Empty path defaults to ROOT_FOLDER
	items, err := GetPath("")
	if err != nil {
		t.Fatalf("GetPath(\"\") failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].Name != "alpha" || items[0].Type != Folder {
		t.Fatalf("expected folder first, got %+v", items[0])
	}
	if items[1].Name != "z.txt" || items[1].Type != File {
		t.Fatalf("expected file second, got %+v", items[1])
	}

	// Subdir includes ".."
	subItems, err := GetPath(sub)
	if err != nil {
		t.Fatalf("GetPath(sub) failed: %v", err)
	}
	if len(subItems) != 1 || subItems[0].Name != ".." {
		t.Fatalf("expected single '..' item in empty subdir, got %+v", subItems)
	}
}

func TestGetPathBlocksTraversal(t *testing.T) {
	root := t.TempDir()
	t.Setenv("ROOT_FOLDER", root)

	outside := filepath.Dir(root)
	_, err := GetPath(outside)
	if !errors.Is(err, os.ErrPermission) {
		t.Fatalf("expected os.ErrPermission for path outside root, got %v", err)
	}
}
