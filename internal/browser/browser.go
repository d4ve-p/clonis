package browser

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func GetPath(path string) ([]FileItem, error) {
	defaultRoot := os.Getenv("ROOT_FOLDER")
	if defaultRoot == "" {
		defaultRoot = "/hostfs"
	}
	defaultRoot = filepath.Clean(defaultRoot)

	if path == "" {
		path = defaultRoot
	}
	path = filepath.Clean(path)

	rel, err := filepath.Rel(defaultRoot, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, os.ErrPermission
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var items []FileItem

	if path != defaultRoot {
		items = append(items, FileItem{
			Name:      "..",
			Path:      filepath.Dir(path),
			Type:      Folder,
			ParentDir: "",
		})
	}

	for _, e := range entries {
		fullPath := filepath.Join(path, e.Name())

		itemType := File
		if e.IsDir() {
			itemType = Folder
		} else if e.Type()&os.ModeSymlink != 0 {
			if info, err := os.Stat(fullPath); err == nil && info.IsDir() {
				itemType = Folder
			}
		}

		items = append(items, FileItem{
			Name:      e.Name(),
			Path:      fullPath,
			Type:      itemType,
			ParentDir: path,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Type != items[j].Type {
			return items[i].Type == Folder
		}

		return items[i].Name < items[j].Name
	})

	return items, nil
}