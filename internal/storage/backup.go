package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"modernc.org/sqlite"
)

// ErrNotDatabase means a file isn't a Debt Reducer database, or is damaged.
var ErrNotDatabase = errors.New("not a Debt Reducer database")

// LatestVersion is the newest migration this build knows: the version a
// database has once it's opened.
func LatestVersion() int {
	files, _ := fs.Glob(migrations, "migrations/*.sql")
	sort.Strings(files)
	if len(files) == 0 {
		return 0
	}
	v, _ := strconv.Atoi(strings.SplitN(filepath.Base(files[len(files)-1]), "_", 2)[0])
	return v
}

// Snapshot writes a consistent copy of db to path, which must not exist.
// VACUUM INTO reads through SQLite, so changes still in the WAL file are
// included and the copy is a single compact file.
func Snapshot(ctx context.Context, db *sql.DB, path string) error {
	_, err := db.ExecContext(ctx, `VACUUM INTO ?`, path)
	return err
}

// Check opens the database file at path read-only, checks it isn't damaged
// and that it's a Debt Reducer database, and returns its version (the last
// migration applied to it).
func Check(ctx context.Context, path string) (int, error) {
	db, err := sql.Open("sqlite", fileURI(path, "ro"))
	if err != nil {
		return 0, err
	}
	defer db.Close()

	var result string
	if err := db.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&result); err != nil {
		return 0, fmt.Errorf("%w: %v", ErrNotDatabase, err)
	}
	if result != "ok" {
		return 0, fmt.Errorf("%w: integrity check: %s", ErrNotDatabase, result)
	}
	var version int
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&version); err != nil {
		return 0, fmt.Errorf("%w: %v", ErrNotDatabase, err)
	}
	var tables int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name IN ('debts', 'settings')`).Scan(&tables); err != nil || tables != 2 || version == 0 {
		return 0, ErrNotDatabase
	}
	return version, nil
}

// Restore replaces everything in db with the database file at path, then
// brings it up to date with the migrations. db stays open: SQLite's backup
// API copies the file's pages into it in one go, so a failure part way
// leaves db as it was.
func Restore(ctx context.Context, db *sql.DB, path string) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	err = conn.Raw(func(dc any) error {
		r, ok := dc.(interface {
			NewRestore(string) (*sqlite.Backup, error)
		})
		if !ok {
			return errors.New("the database driver can't restore")
		}
		b, err := r.NewRestore(fileURI(path, "ro"))
		if err != nil {
			return err
		}
		if _, err := b.Step(-1); err != nil {
			b.Finish()
			return err
		}
		return b.Finish()
	})
	conn.Close()
	if err != nil {
		return err
	}
	return migrate(ctx, db)
}

// fileURI is a SQLite file: URI for path, opened with the given mode.
func fileURI(path, mode string) string {
	p := filepath.ToSlash(path)
	if filepath.VolumeName(path) != "" {
		p = "/" + p // file:/C:/... on Windows
	}
	return "file:" + (&url.URL{Path: p}).EscapedPath() + "?mode=" + mode
}
