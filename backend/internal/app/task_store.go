package app

import (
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
