package service

import (
	"archive/zip"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/lee5i3/debt-reducer/internal/config"
	"github.com/lee5i3/debt-reducer/internal/debt"
	"github.com/lee5i3/debt-reducer/internal/storage"
	"github.com/lee5i3/debt-reducer/internal/version"
)

// A backup is a .zip holding two files:
const (
	backupDB       = "debt-reducer.db" // a copy of the database
	backupManifest = "backup.json"     // what's in it (BackupInfo)
	// maxBackupSize caps an uploaded backup and the database inside it.
	maxBackupSize = 512 << 20
)

var (
	// ErrNotBackup means a file isn't a Debt Reducer backup, or is damaged.
	ErrNotBackup = fmt.Errorf("%w: that file isn't a Debt Reducer backup, or it's damaged", ErrInvalid)
	// ErrBackupTooNew means a backup was made by a newer version of the app
	// than this one, so this one can't read it.
	ErrBackupTooNew = fmt.Errorf("%w: that backup was made with a newer version of Debt Reducer", ErrInvalid)
)

// BackupInfo describes a backup, or the data there is now. It's saved in
// the backup as backup.json.
type BackupInfo struct {
	Created time.Time `json:"created"`
	// AppVersion is the app that made it; Schema is its database version
	// (the last migration), which decides whether this app can restore it.
	AppVersion   string     `json:"app_version"`
	Schema       int        `json:"schema"`
	Debts        int        `json:"debts"`
	Inactive     int        `json:"inactive"`
	MarkedMonths int        `json:"marked_months"`
	LastMarked   time.Time  `json:"last_marked,omitzero"`
	Owed         debt.Money `json:"owed_cents"`
	// File is the backup's file name (set when it's read, not saved).
	File string `json:"-"`
}

// Restored is what a restore did.
type Restored struct {
	From BackupInfo
	// Upgraded is true when the backup came from an older version and was
	// brought up to date.
	Upgraded bool
	// Kept is the backup of the data from before, when one was asked for.
	Kept string
}

// BackupService backs up all of the app's data into one file and restores
// it from one.
type BackupService interface {
	// Current describes the data there is now.
	Current(ctx context.Context) (BackupInfo, error)
	// Write writes a backup of all the data to w.
	Write(ctx context.Context, w io.Writer) (BackupInfo, error)
	// Stage checks an uploaded backup and keeps it for Restore, returning
	// a token for it. Errors are ErrNotBackup or ErrBackupTooNew.
	Stage(ctx context.Context, name string, r io.Reader) (string, BackupInfo, error)
	// Staged is the backup a token from Stage names (ErrNotFound once it's
	// gone).
	Staged(token string) (BackupInfo, error)
	// Restore replaces all the data with a staged backup. With keep, the
	// data from before is first saved as a backup in the data folder.
	Restore(ctx context.Context, token string, keep bool) (Restored, error)
	// FileName is a backup's file name for the given time.
	FileName(t time.Time) string
}

type backupService struct {
	db    *sql.DB
	debts DebtService
	plans PlanService
	// dir is the data folder ("" for an in-memory database), where the
	// copy taken before a restore is saved.
	dir string

	mu     sync.Mutex
	staged map[string]stagedBackup
}

type stagedBackup struct {
	dir  string // a temp folder holding the database
	info BackupInfo
	at   time.Time
}

// stageLife is how long an uploaded backup waits to be restored.
const stageLife = time.Hour

// NewBackupService is a dig constructor for BackupService.
func NewBackupService(db *sql.DB, debts DebtService, plans PlanService, cfg *config.Config) BackupService {
	dir := ""
	if cfg.DBPath != ":memory:" && cfg.DBPath != "" {
		dir = filepath.Dir(cfg.DBPath)
	}
	return &backupService{db: db, debts: debts, plans: plans, dir: dir, staged: map[string]stagedBackup{}}
}

func (s *backupService) FileName(t time.Time) string {
	return "debt-reducer-backup-" + t.Format("2006-01-02-1504") + ".zip"
}

func (s *backupService) Current(ctx context.Context) (BackupInfo, error) {
	info := BackupInfo{Created: time.Now(), AppVersion: version.Version, Schema: storage.LatestVersion()}
	debts, err := s.debts.List(ctx)
	if err != nil {
		return info, err
	}
	info.Debts = len(debts)
	for _, d := range debts {
		if d.Inactive {
			info.Inactive++
		}
	}
	tp, err := s.plans.Tracked(ctx)
	if err != nil {
		return info, err
	}
	info.Owed = tp.Owed
	for _, m := range tp.Months {
		if m.Status != "" {
			info.MarkedMonths++
			info.LastMarked = m.Month
		}
	}
	return info, nil
}

func (s *backupService) Write(ctx context.Context, w io.Writer) (BackupInfo, error) {
	info, err := s.Current(ctx)
	if err != nil {
		return info, err
	}
	tmp, err := os.MkdirTemp("", "debt-reducer-backup-")
	if err != nil {
		return info, err
	}
	defer os.RemoveAll(tmp)
	snap := filepath.Join(tmp, backupDB)
	if err := storage.Snapshot(ctx, s.db, snap); err != nil {
		return info, fmt.Errorf("copy the database: %w", err)
	}
	return info, writeArchive(w, info, snap)
}

// writeArchive zips the manifest and the database copy into w.
func writeArchive(w io.Writer, info BackupInfo, dbFile string) error {
	zw := zip.NewWriter(w)
	m, err := zw.CreateHeader(&zip.FileHeader{Name: backupManifest, Method: zip.Deflate, Modified: info.Created})
	if err != nil {
		return err
	}
	enc := json.NewEncoder(m)
	enc.SetIndent("", "  ")
	if err := enc.Encode(info); err != nil {
		return err
	}
	f, err := os.Open(dbFile)
	if err != nil {
		return err
	}
	defer f.Close()
	d, err := zw.CreateHeader(&zip.FileHeader{Name: backupDB, Method: zip.Deflate, Modified: info.Created})
	if err != nil {
		return err
	}
	if _, err := io.Copy(d, f); err != nil {
		return err
	}
	return zw.Close()
}

func (s *backupService) Stage(ctx context.Context, name string, r io.Reader) (string, BackupInfo, error) {
	s.sweep()
	tmp, err := os.MkdirTemp("", "debt-reducer-restore-")
	if err != nil {
		return "", BackupInfo{}, err
	}
	info, err := readArchive(ctx, r, tmp)
	if err != nil {
		os.RemoveAll(tmp)
		return "", info, err
	}
	info.File = filepath.Base(name)

	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		os.RemoveAll(tmp)
		return "", info, err
	}
	token := hex.EncodeToString(b)
	s.mu.Lock()
	s.staged[token] = stagedBackup{dir: tmp, info: info, at: time.Now()}
	s.mu.Unlock()
	return token, info, nil
}

// readArchive unpacks a backup from r into dir and checks it: the manifest
// is there, the database opens, isn't damaged and isn't newer than this app.
func readArchive(ctx context.Context, r io.Reader, dir string) (BackupInfo, error) {
	var info BackupInfo
	zipFile := filepath.Join(dir, "upload.zip")
	f, err := os.Create(zipFile)
	if err != nil {
		return info, err
	}
	n, err := io.Copy(f, io.LimitReader(r, maxBackupSize+1))
	f.Close()
	if err != nil {
		return info, err
	}
	if n > maxBackupSize {
		return info, ErrNotBackup
	}

	zr, err := zip.OpenReader(zipFile)
	if err != nil {
		return info, ErrNotBackup
	}
	defer zr.Close()
	var haveManifest, haveDB bool
	for _, zf := range zr.File {
		switch zf.Name {
		case backupManifest:
			rc, err := zf.Open()
			if err != nil {
				return info, ErrNotBackup
			}
			err = json.NewDecoder(io.LimitReader(rc, 1<<20)).Decode(&info)
			rc.Close()
			if err != nil {
				return info, ErrNotBackup
			}
			haveManifest = true
		case backupDB:
			if err := extract(zf, filepath.Join(dir, backupDB)); err != nil {
				return info, ErrNotBackup
			}
			haveDB = true
		}
	}
	if !haveManifest || !haveDB {
		return info, ErrNotBackup
	}

	schema, err := storage.Check(ctx, filepath.Join(dir, backupDB))
	if err != nil {
		return info, ErrNotBackup
	}
	info.Schema = schema // trust the database over the manifest
	if schema > storage.LatestVersion() {
		return info, ErrBackupTooNew
	}
	return info, nil
}

// extract writes one file from the archive to path, refusing one bigger
// than a backup can be.
func extract(zf *zip.File, path string) error {
	if zf.UncompressedSize64 > maxBackupSize {
		return errors.New("too big")
	}
	rc, err := zf.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(rc, maxBackupSize+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > maxBackupSize {
		err = errors.New("too big")
	}
	return err
}

func (s *backupService) Staged(token string) (BackupInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.staged[token]
	if !ok || time.Since(b.at) > stageLife {
		return BackupInfo{}, ErrNotFound
	}
	return b.info, nil
}

func (s *backupService) Restore(ctx context.Context, token string, keep bool) (Restored, error) {
	s.mu.Lock()
	b, ok := s.staged[token]
	if ok {
		delete(s.staged, token) // one restore per upload
	}
	s.mu.Unlock()
	if !ok || time.Since(b.at) > stageLife {
		if ok {
			os.RemoveAll(b.dir)
		}
		return Restored{}, ErrNotFound
	}
	defer os.RemoveAll(b.dir)

	res := Restored{From: b.info, Upgraded: b.info.Schema < storage.LatestVersion()}
	if keep && s.dir != "" {
		kept, err := s.keepCurrent(ctx)
		if err != nil {
			return res, fmt.Errorf("back up the current data: %w", err)
		}
		res.Kept = kept
	}
	if err := storage.Restore(ctx, s.db, filepath.Join(b.dir, backupDB)); err != nil {
		return res, fmt.Errorf("restore: %w", err)
	}
	return res, nil
}

// keepCurrent saves a backup of the data there is now in the data folder,
// before a restore replaces it, and returns its path.
func (s *backupService) keepCurrent(ctx context.Context) (string, error) {
	now := time.Now()
	path := filepath.Join(s.dir, "debt-reducer-before-restore-"+now.Format("2006-01-02-150405")+".zip")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	_, err = s.Write(ctx, f)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path)
		return "", err
	}
	return path, nil
}

// sweep removes uploads that were never restored.
func (s *backupService) sweep() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for t, b := range s.staged {
		if time.Since(b.at) > stageLife {
			os.RemoveAll(b.dir)
			delete(s.staged, t)
		}
	}
}
