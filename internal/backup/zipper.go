package backup

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/d4ve-p/clonis/internal/database"
)

func CreateArchive(destPath string, targets []database.Path) error {
	return CreateArchiveWithContext(context.Background(), destPath, targets)
}

func CreateArchiveWithContext(ctx context.Context, destPath string, targets []database.Path) (retErr error) {
	outFile, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := outFile.Close(); closeErr != nil && retErr == nil {
			retErr = closeErr
		}
	}()

	w := zip.NewWriter(outFile)
	defer func() {
		if closeErr := w.Close(); closeErr != nil && retErr == nil {
			retErr = closeErr
		}
	}()

	rootFolder := os.Getenv("ROOT_FOLDER")
	if rootFolder == "" {
		rootFolder = "/hostfs"
	}
	rootFolder = filepath.Clean(rootFolder)
	if resolvedRoot, err := filepath.EvalSymlinks(rootFolder); err == nil {
		rootFolder = resolvedRoot
	}

	addedCount := 0

	for _, target := range targets {
		if err := ctx.Err(); err != nil {
			return err
		}

		walkRoot, err := filepath.EvalSymlinks(target.Path)
		if err != nil {
			log.Printf("Warning: could not resolve symlink %q: %v", target.Path, err)
			continue
		}

		err = filepath.Walk(walkRoot, func(path string, info os.FileInfo, walkErr error) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if walkErr != nil {
				// Log permission/missing errors but don't abort the backup
				log.Printf("Warning: skipping %q: %v", path, walkErr)
				return nil
			}

			entryName, ok := archiveEntryName(path, rootFolder)
			if !ok {
				return nil
			}

			header, err := zip.FileInfoHeader(info)
			if err != nil {
				return err
			}
			header.Name = entryName

			// --- Handle Symlinks ---
			if info.Mode()&os.ModeSymlink != 0 {
				linkTarget, err := os.Readlink(path)
				if err != nil {
					log.Printf("Warning: error reading symlink %q: %v", path, err)
					return nil
				}

				// Symlinks are stored as uncompressed text pointing to the target
				header.Method = zip.Store
				writer, err := w.CreateHeader(header)
				if err != nil {
					return err
				}
				if _, err := writer.Write([]byte(linkTarget)); err != nil {
					return err
				}
				addedCount++
				return nil
			}

			if info.IsDir() {
				header.Name += "/"
				if _, err := w.CreateHeader(header); err != nil {
					return err
				}
				addedCount++
				return nil
			}

			// Regular Files
			file, err := os.Open(path)
			if err != nil {
				if errors.Is(err, os.ErrPermission) || errors.Is(err, os.ErrNotExist) {
					log.Printf("Warning: skipping unreadable file %q: %v", path, err)
					return nil
				}
				return err
			}
			defer file.Close()

			header.Method = zip.Deflate
			writer, err := w.CreateHeader(header)
			if err != nil {
				return err
			}

			if _, err := io.Copy(writer, file); err != nil {
				return err
			}
			addedCount++
			return nil
		})

		if err != nil {
			return err
		}
	}

	if addedCount == 0 {
		return fmt.Errorf("no accessible files found to archive")
	}

	return nil
}

// archiveEntryName converts a filesystem path into a safe, relative,
// forward-slash zip entry name (preventing zip-slip and leading slashes).
func archiveEntryName(path, rootFolder string) (string, bool) {
	cleanPath := filepath.Clean(path)

	var rel string
	if rootFolder != "" {
		if r, err := filepath.Rel(rootFolder, cleanPath); err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator)) {
			rel = r
		}
	}
	if rel == "" {
		rel = strings.TrimPrefix(cleanPath, filepath.VolumeName(cleanPath))
	}

	rel = filepath.ToSlash(rel)
	rel = strings.TrimLeft(rel, "/")
	if rel == "" || rel == "." {
		return "", false
	}

	for _, part := range strings.Split(rel, "/") {
		if part == ".." {
			return "", false
		}
	}

	return rel, true
}