package app

// Permanent removal of a task together with everything hanging off it.
//
// This is deliberately a super-admin-only tool. Ordinary deletion is not part of
// the workflow: tasks are closed and kept for history, points and reports. When a
// task has to disappear completely (test data, a wrongly filed request, an erasure
// request) the super admin can purge it, and the uploaded files on disk must go
// too — otherwise the rows vanish but the bytes linger forever.

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

// purgeTask deletes a task, its subtasks, all dependent rows and every uploaded
// file that belongs to them. The caller has already established that the user is
// the super admin.
func (s *Server) purgeTask(w http.ResponseWriter, r *http.Request, u *User, t *taskRow) error {
	ctx := r.Context()

	// Collect the ids of the task and all of its descendants so the files on disk
	// can be removed as well. A recursive CTE handles arbitrary nesting depth.
	rows, err := dbQuery(ctx, s.DB, `WITH RECURSIVE tree AS (
			SELECT id FROM tasks WHERE id=?/*$1*/
			UNION ALL
			SELECT c.id FROM tasks c JOIN tree ON c.parent_id = tree.id
		) SELECT id FROM tree`, t.ID)
	if err != nil {
		return err
	}
	ids := []int64{}
	for rows.Next() {
		var x int64
		if err := rows.Scan(&x); err == nil {
			ids = append(ids, x)
		}
	}
	rows.Close()
	if len(ids) == 0 {
		ids = []int64{t.ID}
	}

	// Remember the stored filenames before the cascade wipes the rows.
	stored := []string{}
	if frows, err := dbQuery(ctx, s.DB, `SELECT stored_name FROM task_attachments WHERE task_id IN (?/*$1*/)`, ids); err == nil {
		for frows.Next() {
			var n string
			if err := frows.Scan(&n); err == nil && n != "" {
				stored = append(stored, n)
			}
		}
		frows.Close()
	}

	// Subtasks, comments, history, referrals and attachment rows all cascade.
	// Soft references (tickets, code reviews, follow-ups) are ON DELETE SET NULL, so
	// the database detaches them. Points already awarded stay with the person.
	if _, err := dbExec(ctx, s.DB, `DELETE FROM tasks WHERE id=?/*$1*/`, t.ID); err != nil {
		return err
	}
	// Clean up notifications pointing to this deleted task or its subtasks.
	dbExec(ctx, s.DB, `DELETE FROM notifications WHERE link=?/*$1*/ OR link LIKE ?/*$2*/`, "/tasks/"+t.Key, "/tasks/"+t.Key+"-%")

	// The rows are gone; now remove the bytes. A failure here leaves an orphan file
	// but never breaks the request, so report how many were actually cleaned.
	removed := 0
	dir := s.attachStore()
	for _, n := range stored {
		if err := os.Remove(filepath.Join(dir, n)); err == nil {
			removed++
		}
	}

	s.audit(r, u, "task", "تخلیه کامل تسک", "task", t.Key,
		fmt.Sprintf("%s — %d زیرتسک، %d فایل حذف شد", t.Title, len(ids)-1, removed))

	detail := fmt.Sprintf("تسک «%s»", t.Title)
	if len(ids) > 1 {
		detail += fmt.Sprintf(" با %d زیرتسک", len(ids)-1)
	}
	if len(stored) > 0 {
		detail += fmt.Sprintf(" و %d فایل پیوست", len(stored))
	}
	detail += " برای همیشه حذف شد."
	writeJSON(w, 200, H{"ok": true, "detail": detail, "files": removed, "tasks": len(ids)})
	return nil
}
