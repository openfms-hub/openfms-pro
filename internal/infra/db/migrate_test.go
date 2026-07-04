package db

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPendingMigrationsSortsAndSkipsApplied(t *testing.T) {
	dir := t.TempDir()
	writeMigrationFile(t, dir, "000010_late.up.sql")
	writeMigrationFile(t, dir, "000002_business.up.sql")
	writeMigrationFile(t, dir, "000001_init.up.sql")
	writeMigrationFile(t, dir, "000002_business.down.sql")
	writeMigrationFile(t, dir, "README.md")

	pending, err := pendingMigrations(dir, map[int]bool{1: true})
	if err != nil {
		t.Fatalf("pendingMigrations failed: %v", err)
	}

	gotVersions := make([]int, 0, len(pending))
	gotFiles := make([]string, 0, len(pending))
	for _, m := range pending {
		gotVersions = append(gotVersions, m.version)
		gotFiles = append(gotFiles, filepath.Base(m.path))
	}

	if want := []int{2, 10}; !reflect.DeepEqual(gotVersions, want) {
		t.Fatalf("expected versions %v, got %v", want, gotVersions)
	}
	if want := []string{"000002_business.up.sql", "000010_late.up.sql"}; !reflect.DeepEqual(gotFiles, want) {
		t.Fatalf("expected files %v, got %v", want, gotFiles)
	}
}

func TestPendingMigrationsMissingDirectory(t *testing.T) {
	_, err := pendingMigrations(filepath.Join(t.TempDir(), "missing"), nil)
	if err == nil {
		t.Fatal("expected error for missing migrations directory")
	}
}

func TestSplitStatementsKeepsQuotedSemicolons(t *testing.T) {
	sqlText := "INSERT INTO t VALUES ('a;b');\nSELECT $$x;y$$;\nSELECT 1;"
	got := splitStatements(sqlText)
	if len(got) != 3 {
		t.Fatalf("expected 3 statements, got %d: %#v", len(got), got)
	}
}

func writeMigrationFile(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("SELECT 1;"), 0o644); err != nil {
		t.Fatalf("write migration %s: %v", name, err)
	}
}
