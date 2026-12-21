package app

import (
	"fmt"
	"net/http"
	"strings"
)

const trashRetentionDays = 30

func trashTable(kind string) (table, labelCol, refCol string, ok bool) {
	switch kind {
	case "task":
		return "tasks", "title", "key", true
	case "ticket":
		return "tickets", "subject", "number", true
	case "project":
		return "projects", "name", "key", true
	case "knowledge":
		return "knowledge", "title", "category", true
	default:
		return "", "", "", false
	}
}

// trashList returns soft-deleted tasks, tickets, and projects scoped by role:
//   - regular user: only items they deleted (deleted_by = u.ID)
//   - org manager:  only items in their org (org_id = u.OrgID)
//   - super admin:  all items
func (s *Server) trashList(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	items := []map[string]any{}

	queries := []struct {
		kind  string
		query string
	}{
		{
			kind: "task",
			query: `SELECT 'task' AS kind, t.id, t.key AS ref, t.title AS label, t.org_id, t.deleted_at, t.deleted_by,
				COALESCE(du.full_name, du.username, '') AS deleted_by_name,
				GREATEST(0, ?/*$1*/ - DATEDIFF(NOW(), t.deleted_at)) AS days_left
				FROM tasks t LEFT JOIN users du ON du.id = t.deleted_by
				WHERE t.deleted_at IS NOT NULL`,
		},
		{
			kind: "ticket",
			query: `SELECT 'ticket' AS kind, t.id, t.number AS ref, t.subject AS label, t.org_id, t.deleted_at, t.deleted_by,
				COALESCE(du.full_name, du.username, '') AS deleted_by_name,
				GREATEST(0, ?/*$1*/ - DATEDIFF(NOW(), t.deleted_at)) AS days_left
				FROM tickets t LEFT JOIN users du ON du.id = t.deleted_by
				WHERE t.deleted_at IS NOT NULL`,
		},
		{
			kind: "project",
			query: `SELECT 'project' AS kind, p.id, p.key AS ref, p.name AS label, p.org_id, p.deleted_at, p.deleted_by,
				COALESCE(du.full_name, du.username, '') AS deleted_by_name,
				GREATEST(0, ?/*$1*/ - DATEDIFF(NOW(), p.deleted_at)) AS days_left
				FROM projects p LEFT JOIN users du ON du.id = p.deleted_by
				WHERE p.deleted_at IS NOT NULL`,
		},
		{
			kind: "knowledge",
			query: `SELECT 'knowledge' AS kind, k.id, CONCAT('K-', k.id) AS ref, k.title AS label, COALESCE(k.org_id, 0) AS org_id, k.deleted_at, k.deleted_by,
				COALESCE(du.full_name, du.username, '') AS deleted_by_name,
				GREATEST(0, ?/*$1*/ - DATEDIFF(NOW(), k.deleted_at)) AS days_left
				FROM knowledge k LEFT JOIN users du ON du.id = k.deleted_by
				WHERE k.deleted_at IS NOT NULL`,
		},
	}

	for _, qItem := range queries {
		sqlQ := qItem.query
		args := []any{trashRetentionDays}
		if !u.Is(SA) {
			if u.Is(OM) {
				sqlQ += " AND org_id=?/*$2*/"
				args = append(args, u.OrgID)
			} else {
				sqlQ += " AND deleted_by=?/*$2*/"
				args = append(args, u.ID)
			}
		}
		sqlQ += " ORDER BY deleted_at DESC LIMIT 100"
		rows, err := s.list(ctx, sqlQ, args...)
		if err != nil {
			return err
		}
		items = append(items, rows...)
	}

	// Include dismissed user messages (mail, notification, letter) from user_message_dismissals.
	msgQueries := []struct {
		query string
	}{
		{
			query: `SELECT 'notification' AS kind, n.id, CONCAT('N-', n.id) AS ref, n.text AS label, 0 AS org_id,
				d.dismissed_at AS deleted_at, d.user_id AS deleted_by,
				COALESCE(du.full_name, du.username, '') AS deleted_by_name,
				GREATEST(0, ?/*$1*/ - DATEDIFF(NOW(), d.dismissed_at)) AS days_left
				FROM user_message_dismissals d
				JOIN notifications n ON n.id = d.message_id
				LEFT JOIN users du ON du.id = d.user_id
				WHERE d.kind = 'notification'`,
		},
		{
			query: `SELECT 'mail' AS kind, m.id, CONCAT('M-', m.id) AS ref, m.subject AS label, 0 AS org_id,
				d.dismissed_at AS deleted_at, d.user_id AS deleted_by,
				COALESCE(du.full_name, du.username, '') AS deleted_by_name,
				GREATEST(0, ?/*$1*/ - DATEDIFF(NOW(), d.dismissed_at)) AS days_left
				FROM user_message_dismissals d
				JOIN mails m ON m.id = d.message_id
				LEFT JOIN users du ON du.id = d.user_id
				WHERE d.kind = 'mail'`,
		},
		{
			query: `SELECT 'letter' AS kind, l.id, l.number AS ref, l.title AS label, l.org_id,
				d.dismissed_at AS deleted_at, d.user_id AS deleted_by,
				COALESCE(du.full_name, du.username, '') AS deleted_by_name,
				GREATEST(0, ?/*$1*/ - DATEDIFF(NOW(), d.dismissed_at)) AS days_left
				FROM user_message_dismissals d
				JOIN letters l ON l.id = d.message_id
				LEFT JOIN users du ON du.id = d.user_id
				WHERE d.kind = 'letter'`,
		},
	}
	for _, mq := range msgQueries {
		sqlQ := mq.query
		args := []any{trashRetentionDays}
		if !u.Is(SA) {
			if u.Is(OM) {
				sqlQ += " AND du.org_id=?/*$2*/"
				args = append(args, u.OrgID)
			} else {
				sqlQ += " AND d.user_id=?/*$2*/"
				args = append(args, u.ID)
			}
		}
		sqlQ += " ORDER BY d.dismissed_at DESC LIMIT 100"
		rows, err := s.list(ctx, sqlQ, args...)
		if err != nil {
			continue
		}
		items = append(items, rows...)
	}

	writeJSON(w, 200, H{"results": items, "retention_days": trashRetentionDays})
	return nil
}

// trashRestore clears deleted_at/deleted_by on a soft-deleted record or removes a dismissal.
func (s *Server) trashRestore(w http.ResponseWriter, r *http.Request, u *User) error {
	kind := r.PathValue("kind")
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	ctx := r.Context()
	if kind == "notification" || kind == "mail" || kind == "letter" {
		wh := &Where{}
		wh.Add("kind=?", kind)
		wh.Add("message_id=?", id)
		if !u.Is(SA) {
			wh.Add("user_id=?", u.ID)
		}
		if _, err := dbExec(ctx, s.DB, "DELETE FROM user_message_dismissals WHERE "+wh.SQL(), wh.Args...); err != nil {
			return err
		}
		s.audit(r, u, kind, "بازیابی از سطل زباله", kind, fmt.Sprint(id), kind)
		writeJSON(w, 200, H{"ok": true, "detail": "مورد با موفقیت بازیابی شد."})
		return nil
	}
	table, labelCol, _, ok := trashTable(kind)
	if !ok {
		return Bad("نوع مورد نامعتبر است.")
	}
	wh := &Where{}
	wh.Add("id=?", id)
	wh.Add("deleted_at IS NOT NULL")
	if !u.Is(SA) {
		if u.Is(OM) {
			wh.Add("org_id=?", u.OrgID)
		} else {
			wh.Add("deleted_by=?", u.ID)
		}
	}
	var label string
	if err := dbQueryRow(ctx, s.DB, fmt.Sprintf("SELECT %s FROM %s WHERE %s", labelCol, table, wh.SQL()), wh.Args...).Scan(&label); err != nil {
		return ErrNotFound
	}
	if kind == "knowledge" {
		if _, err := dbExec(ctx, s.DB, "UPDATE knowledge SET active=TRUE, deleted_at=NULL, deleted_by=NULL WHERE id=?/*$1*/", id); err != nil {
			return err
		}
	} else {
		if _, err := dbExec(ctx, s.DB, fmt.Sprintf("UPDATE %s SET deleted_at=NULL, deleted_by=NULL WHERE id=?/*$1*/", table), id); err != nil {
			return err
		}
	}
	s.audit(r, u, kind, "بازیابی از سطل زباله", kind, fmt.Sprint(id), label)
	writeJSON(w, 200, H{"ok": true, "detail": "مورد با موفقیت بازیابی شد."})
	return nil
}

// trashPurge permanently deletes a soft-deleted record. Super admin ONLY,
// requiring exact typed name/label confirmation and a non-empty reason.
func (s *Server) trashPurge(w http.ResponseWriter, r *http.Request, u *User) error {
	if !u.Is(SA) {
		return ErrForbidden
	}
	kind := r.PathValue("kind")
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		ConfirmName string `json:"confirm_name"`
		Reason      string `json:"reason"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return Bad("ثبت دلیل برای حذف دائمی الزامی است.")
	}
	ctx := r.Context()
	if kind == "notification" || kind == "mail" || kind == "letter" {
		if _, err := dbExec(ctx, s.DB, `DELETE FROM user_message_dismissals WHERE kind=?/*$1*/ AND message_id=?/*$2*/`, kind, id); err != nil {
			return err
		}
		switch kind {
		case "notification":
			if _, err := dbExec(ctx, s.DB, `DELETE FROM notifications WHERE id=?/*$1*/`, id); err != nil {
				return err
			}
		case "mail":
			if _, err := dbExec(ctx, s.DB, `DELETE FROM mails WHERE id=?/*$1*/`, id); err != nil {
				return err
			}
		case "letter":
			if _, err := dbExec(ctx, s.DB, `UPDATE letters SET archived_at=NOW(), archived_by=?/*$1*/ WHERE id=?/*$2*/`, u.ID, id); err != nil {
				return err
			}
		}
		s.audit(r, u, kind, "حذف دائمی از سطل زباله", kind, fmt.Sprint(id), fmt.Sprintf("%s | دلیل: %s", strings.TrimSpace(in.ConfirmName), reason))
		writeJSON(w, 200, H{"ok": true, "detail": "مورد برای همیشه حذف شد."})
		return nil
	}
	table, labelCol, refCol, ok := trashTable(kind)
	if !ok {
		return Bad("نوع مورد نامعتبر است.")
	}
	var label, ref string
	if err := dbQueryRow(ctx, s.DB, fmt.Sprintf("SELECT %s, %s FROM %s WHERE id=?/*$1*/ AND deleted_at IS NOT NULL", labelCol, refCol, table), id).Scan(&label, &ref); err != nil {
		return ErrNotFound
	}
	typed := strings.TrimSpace(in.ConfirmName)
	if typed != strings.TrimSpace(label) && typed != strings.TrimSpace(ref) {
		return Bad("نام یا شناسه واردشده مطابقت ندارد؛ حذف دائمی لغو شد.")
	}
	if _, err := dbExec(ctx, s.DB, fmt.Sprintf("DELETE FROM %s WHERE id=?/*$1*/", table), id); err != nil {
		return err
	}
	s.audit(r, u, kind, "حذف دائمی از سطل زباله", kind, fmt.Sprint(id), fmt.Sprintf("%s | دلیل: %s", label, reason))
	writeJSON(w, 200, H{"ok": true, "detail": "مورد برای همیشه حذف شد."})
	return nil
}

// letterArchive archives a letter instead of permanently deleting it.
func (s *Server) letterArchive(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	ctx := r.Context()
	wh := &Where{}
	orgScope(wh, u, "org_id")
	if !u.Is(SA) {
		wh.Add("(from_id=? OR reviewer_id=?)", u.ID, u.ID)
	}
	wh.Add("id=?", id)
	var num string
	if err := dbQueryRow(ctx, s.DB, "SELECT number FROM letters WHERE "+wh.SQL(), wh.Args...).Scan(&num); err != nil {
		return ErrNotFound
	}
	if _, err := dbExec(ctx, s.DB, `UPDATE letters SET archived_at=NOW(), archived_by=?/*$1*/ WHERE id=?/*$2*/`, u.ID, id); err != nil {
		return err
	}
	s.audit(r, u, "letter", "آرشیو نامه", "letter", fmt.Sprint(id), num)
	writeJSON(w, 200, H{"ok": true, "detail": "نامه آرشیو شد."})
	return nil
}
