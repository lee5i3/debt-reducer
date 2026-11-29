package handler_test

import (
	"archive/zip"
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lee5i3/debt-reducer/internal/storage"
)

// upload posts a file to /restore the way Settings > Data > Restore does.
func (e *env) upload(name string, data []byte, back string) *httptest.ResponseRecorder {
	e.t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("back", back)
	fw, err := mw.CreateFormFile("file", name)
	if err != nil {
		e.t.Fatal(err)
	}
	fw.Write(data)
	mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/restore", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return e.serve(req)
}

func (e *env) countDebts() int {
	e.t.Helper()
	ds, err := e.debts.List(e.ctx)
	if err != nil {
		e.t.Fatal(err)
	}
	return len(ds)
}

func TestBackupAndRestore(t *testing.T) {
	e := newEnv(t)
	e.addDebt("Visa", 2000, 50, 22)
	e.addDebt("Car loan", 9000, 250, 6)

	rec := e.get("/backup")
	wantStatus(t, rec, http.StatusOK)
	if ct := rec.Header().Get("Content-Type"); ct != "application/zip" {
		t.Errorf("Content-Type = %q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, `filename="debt-reducer-backup-`) || !strings.HasSuffix(cd, `.zip"`) {
		t.Errorf("Content-Disposition = %q", cd)
	}
	backup := rec.Body.Bytes()

	zr, err := zip.NewReader(bytes.NewReader(backup), int64(len(backup)))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
	}
	if strings.Join(names, ",") != "backup.json,debt-reducer.db" {
		t.Errorf("archive has %v", names)
	}

	// Change the data after the backup.
	e.addDebt("Store card", 500, 25, 29)
	if n := e.countDebts(); n != 3 {
		t.Fatalf("debts = %d", n)
	}

	// Uploading opens the restore popup over the page it came from.
	u := wantRedirect(t, e.upload("my-backup.zip", backup, "/debts"))
	token := u.Query().Get("restore")
	if u.Path != "/debts" || token == "" {
		t.Fatalf("upload went to %s", u)
	}
	page := e.get(u.String())
	wantStatus(t, page, http.StatusOK)
	wantBody(t, page, "Restore from backup?", "my-backup.zip", "Your data now", "Back up my current data first", `action="/restore/`+token+`"`)
	if n := e.countDebts(); n != 3 {
		t.Fatalf("uploading changed the data: %d debts", n)
	}

	// Restoring brings the backup back and keeps a copy of what was there.
	u = wantRedirect(t, e.postForm("/restore/"+token, url.Values{"keep": {"1"}}))
	if u.Path != "/" || u.Query().Get("restored") == "" || u.Query().Get("kept") == "" {
		t.Fatalf("restore went to %s", u)
	}
	if n := e.countDebts(); n != 2 {
		t.Errorf("after restore: %d debts, want 2", n)
	}
	kept := filepath.Join(e.dataDir, u.Query().Get("kept"))
	if _, err := os.Stat(kept); err != nil {
		t.Errorf("copy from before: %v", err)
	}
	wantBody(t, e.get(u.String()), "Restored the backup from", "Your data from before is saved as")

	// A token works once.
	u = wantRedirect(t, e.postForm("/restore/"+token, url.Values{}))
	if u.Query().Get("restore_err") != "expired" {
		t.Errorf("second restore went to %s", u)
	}

	// The kept copy restores the three debts.
	data, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	u = wantRedirect(t, e.upload(filepath.Base(kept), data, "/"))
	wantRedirect(t, e.postForm("/restore/"+u.Query().Get("restore"), url.Values{}))
	if n := e.countDebts(); n != 3 {
		t.Errorf("after restoring the kept copy: %d debts, want 3", n)
	}
}

func TestRestoreRefusesOtherFiles(t *testing.T) {
	e := newEnv(t)
	e.addDebt("Visa", 2000, 50, 22)

	u := wantRedirect(t, e.upload("holiday-photos.zip", []byte("not a zip"), "/debts"))
	if u.Path != "/debts" || u.Query().Get("restore_err") != "invalid" {
		t.Fatalf("went to %s", u)
	}
	wantBody(t, e.get(u.String()), "Couldn&#39;t restore holiday-photos.zip", "Nothing was changed")

	// A zip without the backup's files.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("notes.txt")
	w.Write([]byte("hello"))
	zw.Close()
	u = wantRedirect(t, e.upload("other.zip", buf.Bytes(), "/"))
	if u.Query().Get("restore_err") != "invalid" {
		t.Errorf("zip without a backup went to %s", u)
	}
	if n := e.countDebts(); n != 1 {
		t.Errorf("debts = %d", n)
	}
}

func TestRestoreRefusesNewerBackup(t *testing.T) {
	e := newEnv(t)
	e.addDebt("Visa", 2000, 50, 22)
	backup := e.get("/backup").Body.Bytes()

	// Pretend a newer app made it: its database has a migration this one
	// doesn't know.
	newer := rewriteBackupDB(t, backup, func(path string) {
		db, err := storage.OpenPath(path)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		if _, err := db.Exec(`INSERT INTO schema_migrations (version) VALUES (?)`, storage.LatestVersion()+1); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
			t.Fatal(err)
		}
	})
	u := wantRedirect(t, e.upload("new.zip", newer, "/"))
	if u.Query().Get("restore_err") != "newer" {
		t.Fatalf("went to %s", u)
	}
	wantBody(t, e.get(u.String()), "That backup needs a newer Debt Reducer")
}

func TestSettingsHasBackupAndRestore(t *testing.T) {
	e := newEnv(t)
	e.addDebt("Visa", 2000, 50, 22)
	rec := e.get("/debts?settings=1")
	wantStatus(t, rec, http.StatusOK)
	wantBody(t, rec, `href="/backup"`, `id="restore-form"`, `form="restore-form"`, `name="back" value="/debts"`, `data-desktop="backup"`, `data-desktop="restore"`)
}

// rewriteBackupDB unpacks a backup, lets change edit its database file and
// packs it again.
func rewriteBackupDB(t *testing.T, backup []byte, change func(path string)) []byte {
	t.Helper()
	dir := t.TempDir()
	zr, err := zip.NewReader(bytes.NewReader(backup), int64(len(backup)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		files[f.Name], _ = io.ReadAll(rc)
		rc.Close()
	}
	dbPath := filepath.Join(dir, "debt-reducer.db")
	if err := os.WriteFile(dbPath, files["debt-reducer.db"], 0o644); err != nil {
		t.Fatal(err)
	}
	change(dbPath)
	if files["debt-reducer.db"], err = os.ReadFile(dbPath); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	for _, name := range []string{"backup.json", "debt-reducer.db"} {
		w, _ := zw.Create(name)
		w.Write(files[name])
	}
	zw.Close()
	return out.Bytes()
}
