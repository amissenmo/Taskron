package app

import (
	"os"
	"path/filepath"
	"strings"
	"fmt"
	"net/http"
)

// Task Store is the manager's workbench: one list where a task can be referred
// to a person/unit and rated. It only exposes tasks the caller already may see.
func (s *Server) taskStore(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	org := u.OrgID
	if u.Is(SA) && q(r, "org") != "" {
		org = int64(qInt(r, "org", 0))
	}
	wh := &Where{}
	taskScope(wh, u, "t")
	if org != 0 {
		wh.Add("t.org_id=?", org)
	}
	if v := NormalizeFA(q(r, "q")); v != "" {
		wh.Add("(t.search_text LIKE ? OR t.key LIKE ?)", "%"+v+"%", "%"+v+"%")
	}
	if v := q(r, "status"); v != "" {
		wh.Add("t.status=?", v)
	}
	if v := q(r, "state"); v == "unassigned" {
		wh.Add("t.assignee_id IS NULL AND t.status NOT IN ('done','rejected')")
	} else if v == "inbox" {
		wh.Add("(t.current_holder_id=? OR t.assignee_id=?) AND t.status NOT IN ('done','rejected')", u.ID, u.ID)
	}
	if v := q(r, "rating"); v != "" {
		wh.Add("t.rating=?", v)
	}
	lastReferral := `(SELECT x.created_at FROM task_referrals x WHERE x.task_id=t.id ORDER BY x.created_at DESC LIMIT 1)`
	cols := taskCols + `,
		COALESCE((SELECT usr.full_name FROM task_referrals rr LEFT JOIN users usr ON usr.id=rr.to_user
			WHERE rr.task_id=t.id ORDER BY rr.created_at DESC, rr.id DESC LIMIT 1),'') AS last_referral_to,
		COALESCE((SELECT un.name FROM task_referrals rr LEFT JOIN units un ON un.id=rr.to_unit
			WHERE rr.task_id=t.id ORDER BY rr.created_at DESC, rr.id DESC LIMIT 1),'') AS last_referral_unit,
		` + lastReferral + ` AS last_referral_at,
		EXISTS (SELECT 1 FROM task_referrals rr WHERE rr.task_id=t.id
			AND (t.current_holder_id=rr.to_user OR t.assignee_id=rr.to_user)) AS reached_inbox`
	base := taskJoins + " WHERE " + wh.SQL()
	res, err := s.page(r, cols, base, "t.created_at DESC, t.id DESC", wh.Args, 25)
	if err != nil {
		return err
	}
	for _, m := range res["results"].([]map[string]any) {
		labelTask(m)
		m["can_score"] = canScore(u)
		m["can_refer"] = taskActions(u, &taskRow{Status: fmt.Sprint(m["status"]), CreatorID: ptrID(m["creator_id"]), AssigneeID: ptrID(m["assignee_id"])})["refer"]
	}

	people, _ := s.list(ctx, `SELECT u.id, u.full_name AS name, u.role, u.unit_id, un.name AS unit,
		(SELECT count(*) FROM tasks x WHERE x.assignee_id=u.id AND x.status NOT IN ('done','rejected')) AS open_tasks
		FROM users u LEFT JOIN units un ON un.id=u.unit_id
		WHERE u.active AND u.role NOT IN ('customer','super_admin') AND (?/*$1*/=0 OR u.org_id=?/*$1*/)
		ORDER BY u.full_name LIMIT 300`, org)
	for _, m := range people {
		m["role_label"] = RoleLabels[fmt.Sprint(m["role"])]
	}
	units, _ := s.list(ctx, `SELECT id, name, kind FROM units WHERE (?/*$1*/=0 OR org_id=?/*$1*/) ORDER BY name`, org)
	res["people"] = people
	res["units"] = units
	writeJSON(w, 200, res)
	return nil
}

func ptrID(v any) *int64 {
	n := toInt64(v)
	if n == 0 {
		return nil
	}
	return &n
}

// taskStoreBulkDelete deletes selected tasks. Super admin only (destructive).
func (s *Server) taskStoreBulkDelete(w http.ResponseWriter, r *http.Request, u *User) error {
	if !u.Is(SA) {
		return ErrForbidden
	}
	var in struct { Keys []string `json:"keys"` }
	if err := decode(r, &in); err != nil { return err }
	if len(in.Keys) == 0 { return Bad("هیچ تسکی انتخاب نشده است.") }
	if len(in.Keys) > 200 { return Bad("حداکثر ۲۰۰ تسک در هر بار قابل حذف است.") }
	ctx := r.Context()
	deleted := 0
	for _, key := range in.Keys {
		key = strings.TrimSpace(key)
		if key == "" { continue }
		t, err := s.findTask(ctx, u, key)
		if err != nil { continue }
		// reuse purge logic by inlining minimal safe delete+file cleanup
		tree, err := s.list(ctx, `WITH RECURSIVE tree AS (
			SELECT id FROM tasks WHERE id=?/*$1*/
			UNION ALL
			SELECT c.id FROM tasks c JOIN tree ON c.parent_id = tree.id
		) SELECT id FROM tree`, t.ID)
		if err != nil { return err }
		ids := []int64{}
		for _, row := range tree { ids = append(ids, toInt64(row["id"])) }
		if len(ids) == 0 { ids = []int64{t.ID} }
		stored := []string{}
		for _, id := range ids {
			frows, err := s.list(ctx, `SELECT stored_name FROM task_attachments WHERE task_id=?/*$1*/`, id)
			if err == nil {
				for _, row := range frows { if n := fmt.Sprint(row["stored_name"]); n != "" && n != "<nil>" { stored = append(stored, n) } }
			}
		}
		if _, err := dbExec(ctx, s.DB, `DELETE FROM tasks WHERE id=?/*$1*/`, t.ID); err != nil { return err }
		dir := s.attachStore()
		for _, n := range stored { _ = os.Remove(filepath.Join(dir, n)) }
		s.audit(r, u, "task", "حذف گروهی تسک", "task", t.Key, t.Title)
		deleted++
	}
	if deleted == 0 { return Bad("تسک معتبری برای حذف پیدا نشد.") }
	writeJSON(w, 200, map[string]any{"detail": fmt.Sprintf("%d تسک حذف شد.", deleted), "deleted": deleted})
	return nil
}

// taskStoreBulkUpdate applies safe batch edits (category/status) to selected tasks.
func (s *Server) taskStoreBulkUpdate(w http.ResponseWriter, r *http.Request, u *User) error {
	if !u.Is(SA, OM, PM, SV) {
		return ErrForbidden
	}
	var in struct {
		Keys     []string `json:"keys"`
		Category *string  `json:"category"`
		Status   *string  `json:"status"`
	}
	if err := decode(r, &in); err != nil { return err }
	if len(in.Keys) == 0 { return Bad("هیچ تسکی انتخاب نشده است.") }
	if len(in.Keys) > 200 { return Bad("حداکثر ۲۰۰ تسک در هر بار قابل ویرایش است.") }
	if in.Category == nil && (in.Status == nil || strings.TrimSpace(*in.Status) == "") {
		return Bad("هیچ تغییری انتخاب نشده است.")
	}
	status := ""
	if in.Status != nil {
		status = strings.TrimSpace(*in.Status)
		if status != "" {
			if _, ok := TaskStatusLabels[status]; !ok { return Bad("وضعیت انتخاب‌شده معتبر نیست.") }
		}
	}
	ctx := r.Context()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil { return err }
	defer tx.Rollback()
	updated := 0
	for _, key := range in.Keys {
		key = strings.TrimSpace(key)
		if key == "" { continue }
		var id int64
		var currentStatus string
		var orgID int64
		if err := dbQueryRow(ctx, tx, `SELECT id, status, org_id FROM tasks WHERE key=?/*$1*/ LIMIT 1`, key).Scan(&id, &currentStatus, &orgID); err != nil { continue }
		if !u.Is(SA) && orgID != u.OrgID { continue }
		sets := []string{}
		args := []any{}
		if in.Category != nil {
			sets = append(sets, "category=?")
			args = append(args, strings.TrimSpace(*in.Category))
		}
		if status != "" && status != currentStatus {
			if status == "done" {
				if err := ensureTaskCanComplete(ctx, tx, id); err != nil { return err }
				sets = append(sets, "status=?", "completed_at=COALESCE(completed_at, now())")
				args = append(args, status)
			} else {
				sets = append(sets, "status=?", "completed_at=NULL")
				args = append(args, status)
			}
		}
		if len(sets) == 0 { continue }
		sets = append(sets, "updated_at=now()")
		args = append(args, id)
		q := "UPDATE tasks SET " + strings.Join(sets, ", ") + " WHERE id=?"
		if _, err := dbExec(ctx, tx, q, args...); err != nil { return err }
		dbExec(ctx, tx, `INSERT INTO task_history(task_id, user_id, field, new_value) VALUES (?/*$1*/,?/*$2*/,'ویرایش گروهی',?/*$3*/)`, id, u.ID, "bulk update")
		updated++
	}
	if err := tx.Commit(); err != nil { return err }
	writeJSON(w, 200, map[string]any{"detail": fmt.Sprintf("%d تسک به‌روزرسانی شد.", updated), "updated": updated})
	return nil
}
