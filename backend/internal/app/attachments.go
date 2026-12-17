package app

// File attachments on tasks. A task can carry uploaded files (screenshots,
// logs, documents) and, once the work is done, files that document the
// resolution. Files live on disk under the data directory and are referenced
// by task_attachments.

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

const (
	maxAttachSize = 500 << 10 // 500 KB per image
	attachDir     = "uploads"
)

// readTaskImage accepts only real JPG images up to 500 KB.
func readTaskImage(file multipart.File, hdr *multipart.FileHeader) ([]byte, error) {
	ext := strings.ToLower(filepath.Ext(hdr.Filename))
	if ext != ".jpg" && ext != ".jpeg" {
		return nil, Bad("فرمت فایل مجاز نیست؛ فقط تصویر JPG قابل آپلود است.")
	}
	data, err := io.ReadAll(io.LimitReader(file, maxAttachSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, Bad("فایل خالی است.")
	}
	if len(data) > maxAttachSize {
		return nil, Bad("حجم فایل بیش از ۵۰۰ کیلوبایت است.")
	}
	if http.DetectContentType(data) != "image/jpeg" {
		return nil, Bad("فرمت فایل مجاز نیست؛ فقط تصویر JPG قابل آپلود است.")
	}
	return data, nil
}

// attachStore returns the directory where uploaded files are kept.
func (s *Server) attachStore() string {
	base := os.Getenv("DATA_DIR")
	if base == "" {
		base = "./data"
	}
	return filepath.Join(base, attachDir)
}

// safeFileName keeps the original name readable but strips any path or
// dangerous characters so a stored name can never escape the upload folder.
func safeFileName(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		case r == '.' || r == '-' || r == '_':
			return r
		case r == ' ':
			return '_'
		default:
			return -1
		}
	}, name)
	if name == "" || name == "." || name == ".." {
		return "file"
	}
	return name
}

// taskUpload stores one uploaded file against a task and returns the record.
func (s *Server) taskUpload(w http.ResponseWriter, r *http.Request, u *User) error {
	t, err := s.findTask(r.Context(), u, chi.URLParam(r, "key"))
	if err != nil {
		return err
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxAttachSize+(1<<20))
	if err := r.ParseMultipartForm(maxAttachSize); err != nil {
		return Bad("حجم فایل بیش از ۵۰۰ کیلوبایت است.")
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		return Bad("فایلی انتخاب نشده است.")
	}
	defer file.Close()
	data, err := readTaskImage(file, hdr)
	if err != nil {
		return err
	}

	kind := strings.TrimSpace(r.FormValue("kind"))
	if kind != "resolution" {
		kind = "task"
	}
	note := strings.TrimSpace(r.FormValue("note"))
	original := safeFileName(hdr.Filename)
	stored := fmt.Sprintf("%d_%d.jpg", t.ID, time.Now().UnixNano())

	dir := s.attachStore()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	dst := filepath.Join(dir, stored)
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		return err
	}
	written := int64(len(data))

	ctx := r.Context()
	var id int64
	if err := dbQueryRow(ctx, s.DB, `INSERT INTO task_attachments(task_id, uploader_id, filename, stored_name, content_type, size_bytes, kind, note)
		VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/)`,
		t.ID, u.ID, original, stored, "image/jpeg", written, kind, note).Scan(&id); err != nil {
		os.Remove(dst)
		return err
	}
	s.audit(r, u, "task", "بارگذاری فایل", "task", t.Key, original)
	writeJSON(w, 201, H{"id": id, "filename": original, "size": written, "kind": kind})
	return nil
}

// taskAttachments lists the files attached to a task.
func (s *Server) taskAttachments(w http.ResponseWriter, r *http.Request, u *User) error {
	t, err := s.findTask(r.Context(), u, chi.URLParam(r, "key"))
	if err != nil {
		return err
	}
	items, _ := s.list(r.Context(), `SELECT a.id, a.filename, a.content_type, a.size_bytes, a.kind, a.note, a.created_at,
		us.full_name AS uploader, (a.uploader_id = ?/*$2*/) AS is_owner
		FROM task_attachments a LEFT JOIN users us ON us.id=a.uploader_id
		WHERE a.task_id=?/*$1*/ ORDER BY a.created_at`, t.ID, u.ID)
	for _, x := range items {
		x["can_edit"] = u.Is(Managers...) || (u.Role == DEV && t.ParentID != nil) || toInt64(x["is_owner"]) == 1 || is(t.AssigneeID, u.ID) || is(t.HolderID, u.ID)
	}
	writeJSON(w, 200, H{"results": items})
	return nil
}

// taskAttachmentFile streams an attachment back to the browser.
func (s *Server) taskAttachmentFile(w http.ResponseWriter, r *http.Request, u *User) error {
	t, err := s.findTask(r.Context(), u, chi.URLParam(r, "key"))
	if err != nil {
		return err
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var stored, name, ctype string
	if err := dbQueryRow(r.Context(), s.DB, `SELECT stored_name, filename, content_type FROM task_attachments WHERE id=?/*$1*/ AND task_id=?/*$2*/`, id, t.ID).Scan(&stored, &name, &ctype); err != nil {
		return ErrNotFound
	}
	path := filepath.Join(s.attachStore(), stored)
	f, err := os.Open(path)
	if err != nil {
		return ErrNotFound
	}
	defer f.Close()
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Content-Disposition", "inline; filename*=UTF-8''"+urlEscape(name))
	io.Copy(w, f)
	return nil
}

// canManageAttachment lets managers, the uploader, the assignee and the holder edit or remove a file.
func canManageAttachment(u *User, t *taskRow, owner *int64) bool {
	devSubtask := u.Role == DEV && t.ParentID != nil
	return u.Is(Managers...) || devSubtask || (owner != nil && *owner == u.ID) || is(t.AssigneeID, u.ID) || is(t.HolderID, u.ID)
}

// taskAttachmentReplace swaps the stored file behind an existing attachment (wrong file uploaded).
func (s *Server) taskAttachmentReplace(w http.ResponseWriter, r *http.Request, u *User) error {
	t, err := s.findTask(r.Context(), u, chi.URLParam(r, "key"))
	if err != nil {
		return err
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var oldStored, oldNote string
	var owner *int64
	if err := dbQueryRow(r.Context(), s.DB, `SELECT stored_name, uploader_id, note FROM task_attachments WHERE id=?/*$1*/ AND task_id=?/*$2*/`, id, t.ID).Scan(&oldStored, &owner, &oldNote); err != nil {
		return ErrNotFound
	}
	if !canManageAttachment(u, t, owner) {
		return ErrForbidden
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxAttachSize+(1<<20))
	if err := r.ParseMultipartForm(maxAttachSize); err != nil {
		return Bad("حجم فایل بیش از ۵۰۰ کیلوبایت است.")
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		return Bad("فایلی انتخاب نشده است.")
	}
	defer file.Close()
	data, err := readTaskImage(file, hdr)
	if err != nil {
		return err
	}
	note := strings.TrimSpace(r.FormValue("note"))
	if _, ok := r.MultipartForm.Value["note"]; !ok {
		note = oldNote
	}
	original := safeFileName(hdr.Filename)
	stored := fmt.Sprintf("%d_%d.jpg", t.ID, time.Now().UnixNano())
	dir := s.attachStore()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	dst := filepath.Join(dir, stored)
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		return err
	}
	written := int64(len(data))
	ctx := r.Context()
	if _, err := dbExec(ctx, s.DB, `UPDATE task_attachments SET filename=?/*$1*/, stored_name=?/*$2*/, content_type=?/*$3*/, size_bytes=?/*$4*/, note=?/*$5*/ WHERE id=?/*$6*/ AND task_id=?/*$7*/`,
		original, stored, "image/jpeg", written, note, id, t.ID); err != nil {
		os.Remove(dst)
		return err
	}
	if oldStored != stored {
		os.Remove(filepath.Join(dir, oldStored))
	}
	s.audit(r, u, "task", "جایگزینی فایل", "task", t.Key, original)
	writeJSON(w, 200, H{"ok": true, "detail": "فایل جایگزین شد.", "filename": original, "size": written})
	return nil
}

// taskAttachmentDelete removes an attachment and its file.
func (s *Server) taskAttachmentDelete(w http.ResponseWriter, r *http.Request, u *User) error {
	t, err := s.findTask(r.Context(), u, chi.URLParam(r, "key"))
	if err != nil {
		return err
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var stored string
	var owner *int64
	if err := dbQueryRow(r.Context(), s.DB, `SELECT stored_name, uploader_id FROM task_attachments WHERE id=?/*$1*/ AND task_id=?/*$2*/`, id, t.ID).Scan(&stored, &owner); err != nil {
		return ErrNotFound
	}
	if !canManageAttachment(u, t, owner) {
		return ErrForbidden
	}
	if _, err := dbExec(r.Context(), s.DB, `DELETE FROM task_attachments WHERE id=?/*$1*/`, id); err != nil {
		return err
	}
	os.Remove(filepath.Join(s.attachStore(), stored))
	writeJSON(w, 200, H{"ok": true, "detail": "فایل حذف شد."})
	return nil
}

func urlEscape(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' {
			b.WriteByte(c)
		} else {
			b.WriteString(fmt.Sprintf("%%%02X", c))
		}
	}
	return b.String()
}

// attachCount is a small helper for the task list so the UI can show a paperclip.
func (s *Server) attachCount(ctx context.Context, taskID int64) int {
	var n int
	dbQueryRow(ctx, s.DB, `SELECT count(*) FROM task_attachments WHERE task_id=?/*$1*/`, taskID).Scan(&n)
	return n
}
