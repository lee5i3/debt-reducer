package handler

import (
	"bytes"
	"errors"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/lee5i3/debt-reducer/internal/service"
	"github.com/lee5i3/debt-reducer/web/views/components"
)

// Backup sends a backup of all the data as a .zip named with the date and
// time. The desktop app saves it where the person picked (File > Back Up
// Data...); a browser downloads it.
func (h *Handler) Backup(w http.ResponseWriter, r *http.Request) {
	var buf bytes.Buffer
	info, err := h.backups.Write(r.Context(), &buf)
	if err != nil {
		h.errorPage(w, r, "", err)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+h.backups.FileName(info.Created)+`"`)
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = buf.WriteTo(w)
}

// UploadBackup takes the backup to restore (a "file" upload) and opens the
// restore popup over the page it came from, so the person can check it
// first. A file that can't be restored goes back with a message instead.
func (h *Handler) UploadBackup(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 600<<20)
	back := localURL(r.FormValue("back"))
	f, hdr, err := r.FormFile("file")
	if err != nil {
		redirectWith(w, r, back, url.Values{"restore_err": {"invalid"}})
		return
	}
	defer f.Close()
	token, info, err := h.backups.Stage(r.Context(), hdr.Filename, f)
	switch {
	case errors.Is(err, service.ErrBackupTooNew):
		redirectWith(w, r, back, url.Values{"restore_err": {"newer"}, "v": {info.AppVersion}})
		return
	case err != nil:
		if !errors.Is(err, service.ErrNotBackup) {
			h.log.Error("stage backup", "err", err)
		}
		redirectWith(w, r, back, url.Values{"restore_err": {"invalid"}, "file": {filepath.Base(hdr.Filename)}})
		return
	}
	redirectWith(w, r, back, url.Values{"restore": {token}})
}

// RestoreBackup replaces the data with an uploaded backup (from the
// restore popup) and goes to the plan with a message saying what happened.
func (h *Handler) RestoreBackup(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	res, err := h.backups.Restore(r.Context(), chi.URLParam(r, "token"), r.PostFormValue("keep") == "1")
	if errors.Is(err, service.ErrNotFound) {
		redirectWith(w, r, "/", url.Values{"restore_err": {"expired"}})
		return
	}
	if err != nil {
		h.log.Error("restore backup", "err", err)
		redirectWith(w, r, "/", url.Values{"restore_err": {"failed"}})
		return
	}
	q := url.Values{"restored": {res.From.Created.Format(time.RFC3339)}}
	if res.Kept != "" {
		q.Set("kept", filepath.Base(res.Kept))
	}
	if res.Upgraded && res.From.AppVersion != "" {
		q.Set("v", res.From.AppVersion)
	}
	// Plan needs an active debt; without one the debt list is the start.
	to := "/"
	if debts, err := h.debts.List(r.Context()); err == nil && countActive(debts) == 0 {
		to = "/debts"
	}
	redirectWith(w, r, to, q)
}

// redirectWith goes to the local URL to with q added to its query.
func redirectWith(w http.ResponseWriter, r *http.Request, to string, q url.Values) {
	u, _ := url.Parse(to)
	v := u.Query()
	for k, vals := range q {
		v[k] = vals
	}
	u.RawQuery = v.Encode()
	http.Redirect(w, r, u.String(), http.StatusSeeOther)
}

// backupKeys are the query keys the backup messages and the restore popup
// use; closing them goes back to the page without them.
var backupKeys = []string{"restore", "restore_err", "restored", "kept", "v", "file", "backed_up"}

// withBackup adds the backup and restore messages, and the restore popup
// when ?restore= names an uploaded backup.
func (h *Handler) withBackup(r *http.Request, s *components.Shell) {
	q := r.URL.Query()
	switch q.Get("restore_err") {
	case "newer":
		v := q.Get("v")
		if v == "" {
			v = "a newer version"
		} else {
			v = "version " + v
		}
		s.FlashError = "That backup needs a newer Debt Reducer: it was made with " + v + ". Update the app (Help › Check for Updates), then restore it again. Nothing was changed."
	case "invalid":
		name := q.Get("file")
		if name == "" {
			name = "that file"
		}
		s.FlashError = "Couldn't restore " + name + ": it isn't a Debt Reducer backup, or it's damaged. Nothing was changed."
	case "expired":
		s.FlashError = "That backup wasn't restored: it was uploaded over an hour ago. Choose it again to restore it. Nothing was changed."
	case "failed":
		s.FlashError = "The backup couldn't be restored. Your data is as it was."
	}
	if at, err := time.Parse(time.RFC3339, q.Get("restored")); err == nil {
		msg := "Restored the backup from " + at.Local().Format("Jan 2, 2006") + "."
		if v := q.Get("v"); v != "" {
			msg += " It was made with version " + v + " and has been updated to work with this one."
		}
		if k := q.Get("kept"); k != "" {
			msg += " Your data from before is saved as " + k + " in your data folder."
		}
		s.Flash = msg
	}
	if p := q.Get("backed_up"); p != "" {
		s.Flash = "Your data is backed up to " + p + "."
		s.FlashBackup = true
	}

	token := q.Get("restore")
	if token == "" {
		return
	}
	from, err := h.backups.Staged(token)
	if err != nil {
		s.FlashError = "That backup wasn't restored: it was uploaded over an hour ago. Choose it again to restore it. Nothing was changed."
		return
	}
	now, err := h.backups.Current(r.Context())
	if err != nil {
		h.log.Warn("describe current data", "err", err)
	}
	s.Restore = &components.RestoreView{Token: token, From: from, Now: now}
}
