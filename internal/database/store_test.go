package database

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/d4ve-p/clonis/internal/model"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)

	store := &Store{Db: db}
	if err := store.migrate(); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestStoreCRUD(t *testing.T) {
	s := newTestStore(t)

	// Defaults seeded
	settings, err := s.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings["backup_interval"] != "0 3 * * *" || settings["retention_count"] != "5" {
		t.Fatalf("unexpected default settings: %+v", settings)
	}

	if err := s.UpdateSetting("retention_count", "10"); err != nil {
		t.Fatal(err)
	}
	settings, err = s.GetSettings()
	if err != nil || settings["retention_count"] != "10" {
		t.Fatalf("expected updated retention_count=10, got %+v (err=%v)", settings, err)
	}

	// Paths CRUD
	if err := s.AddPath("/hostfs/var/www", "folder"); err != nil {
		t.Fatal(err)
	}
	paths, err := s.GetPaths()
	if err != nil || len(paths) != 1 {
		t.Fatalf("expected 1 path, got %+v (err=%v)", paths, err)
	}
	if err := s.DeletePath(paths[0].ID); err != nil {
		t.Fatal(err)
	}
	paths, err = s.GetPaths()
	if err != nil || len(paths) != 0 {
		t.Fatalf("expected 0 paths after delete, got %+v (err=%v)", paths, err)
	}

	// Logs CRUD
	id, err := s.CreateLog(model.LogEntry{Status: "IN_PROGRESS", Message: "started"})
	if err != nil || id <= 0 {
		t.Fatalf("CreateLog failed: id=%d err=%v", id, err)
	}
	if err := s.UpdateLog(model.LogEntry{ID: id, Status: "SUCCESS", Message: "done", TotalSizeBytes: 1234}); err != nil {
		t.Fatal(err)
	}
	logs, err := s.GetRecentLogs(5)
	if err != nil || len(logs) != 1 {
		t.Fatalf("expected 1 log, got %+v (err=%v)", logs, err)
	}
	if logs[0].Status != "SUCCESS" || logs[0].TotalSizeBytes != 1234 || logs[0].CompletedAt == nil {
		t.Fatalf("unexpected log entry: %+v", logs[0])
	}
}
