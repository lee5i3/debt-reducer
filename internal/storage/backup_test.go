package storage

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// A file database in WAL mode, like the app's: a snapshot includes changes
// still in the WAL, and a restore replaces the data while the database stays
// open.
func TestSnapshotCheckRestore(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := OpenPath(filepath.Join(dir, "live.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	count := func() int {
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM notes`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	if _, err := db.Exec(`CREATE TABLE notes (x TEXT); INSERT INTO notes VALUES ('a'), ('b')`); err != nil {
		t.Fatal(err)
	}
	snap := filepath.Join(dir, "snap.db")
	if err := Snapshot(ctx, db, snap); err != nil {
		t.Fatal(err)
	}
	v, err := Check(ctx, snap)
	if err != nil {
		t.Fatal(err)
	}
	if v != LatestVersion() {
		t.Errorf("version = %d, want %d", v, LatestVersion())
	}

	if _, err := db.Exec(`INSERT INTO notes VALUES ('c')`); err != nil {
		t.Fatal(err)
	}
	if err := Restore(ctx, db, snap); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 2 {
		t.Errorf("after restore: %d notes, want 2", n)
	}
	// Still a working database afterwards.
	if _, err := db.Exec(`INSERT INTO notes VALUES ('d')`); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 3 {
		t.Errorf("after insert: %d notes, want 3", n)
	}
}

func TestCheckRefusesOtherFiles(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	junk := filepath.Join(dir, "junk.db")
	os.WriteFile(junk, []byte("this is not a database at all, just some text"), 0o644)
	if _, err := Check(ctx, junk); !errors.Is(err, ErrNotDatabase) {
		t.Errorf("junk: err = %v", err)
	}

	// A SQLite database that isn't the app's.
	other := filepath.Join(dir, "other.db")
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(other))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE x (y)`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if _, err := Check(ctx, other); !errors.Is(err, ErrNotDatabase) {
		t.Errorf("other database: err = %v", err)
	}
}
