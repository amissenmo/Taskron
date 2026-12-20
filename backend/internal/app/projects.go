package app

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

func projectScope(wh *Where, u *User) {
	switch u.Role {
	case SA:
	case OM, PM:
		wh.Add("p.org_id=?", u.OrgID)
	case CUS:
		wh.Add("p.customer_id=?", u.ID)
	default:
		// A project belongs to every colleague who actually has work in it.
		// Do not require p.org_id here: older data can have a project and its
		// tasks pointing at different organizations, while the task relation
		// is the real proof that this person is assigned to the project.
		wh.Add("(p.manager_id=? OR p.customer_id=? OR p.id IN (SELECT DISTINCT project_id FROM tasks WHERE project_id IS NOT NULL AND (assignee_id=? OR creator_id=? OR current_holder_id=?)))",
			u.ID, u.ID, u.ID, u.ID, u.ID)
	}
}

const projectCols = `p.id, p.key, p.name, p.description, p.methodology, p.status, p.org_id, o.name AS org, p.unit_id, un.name AS unit,
	p.manager_id, m.full_name AS manager, p.customer_id, c.full_name AS customer, p.repo_url, p.budget, p.start_date, p.end_date, p.created_at,
	(SELECT count(*) FROM tasks t WHERE t.project_id=p.id AND t.parent_id IS NULL) AS total,
	(SELECT count(*) FROM tasks t WHERE t.project_id=p.id AND t.parent_id IS NULL AND t.status='done') AS done,
	(SELECT count(*) FROM tasks t WHERE t.project_id=p.id AND t.parent_id IS NULL AND t.status NOT IN ('done','rejected') AND t.due_date < CURRENT_DATE) AS overdue,
	(SELECT COALESCE(sum(amount),0) FROM payments x WHERE x.project_id=p.id AND x.status='confirmed') AS paid`

const projectJoins = ` FROM projects p JOIN organizations o ON o.id=p.org_id LEFT JOIN units un ON un.id=p.unit_id
	LEFT JOIN users m ON m.id=p.manager_id LEFT JOIN users c ON c.id=p.customer_id`

func labelProject(m map[string]any) {
	m["status_label"] = ProjectStatusLabels[fmt.Sprint(m["status"])]
	total, done := toInt64(m["total"]), toInt64(m["done"])
	if total > 0 {
		m["progress"] = 100 * done / total
	} else {
		m["progress"] = 0
	}
}

func (s *Server) projectVisible(ctx context.Context, u *User, id int64) (map[string]any, error) {
	wh := &Where{}
	projectScope(wh, u)
	wh.Add("p.id=?", id)
	m, err := s.one(ctx, "SELECT "+projectCols+projectJoins+" WHERE "+wh.SQL(), wh.Args...)
	if err != nil {
		return nil, err
	}
	labelProject(m)
	return m, nil
}

func (s *Server) projectList(w http.ResponseWriter, r *http.Request, u *User) error {
	wh := &Where{}
	projectScope(wh, u)
	if v := NormalizeFA(q(r, "q")); v != "" {
		wh.Add("(lower(p.name) LIKE ? OR lower(p.key) LIKE ? OR lower(p.description) LIKE ?)", "%"+v+"%", "%"+v+"%", "%"+v+"%")
	}
	if v := q(r, "status"); v != "" {
		wh.Add("p.status=?", v)
	}
	if v := q(r, "manager"); v != "" {
		wh.Add("p.manager_id=?", v)
	}
	if v := q(r, "org"); v != "" && u.Is(SA) {
		wh.Add("p.org_id=?", v)
	}
	items, err := s.list(r.Context(), "SELECT "+projectCols+projectJoins+" WHERE "+wh.SQL()+" ORDER BY p.status, p.created_at DESC LIMIT 500", wh.Args...)
	if err != nil {
		return err
	}
	for _, m := range items {
		labelProject(m)
	}
	if wantsExcel(r) {
		rows := [][]any{}
		for _, m := range items {
			rows = append(rows, []any{m["key"], m["name"], m["org"], m["unit"], m["manager"], m["customer"], m["status_label"], m["start_date"], m["end_date"],
				m["total"], m["done"], m["overdue"], m["progress"], m["budget"], m["paid"]})
		}
		return s.excel(w, r, u, "فهرست پروژه‌ها", []Col{{"کلید", 9}, {"نام پروژه", 28}, {"سازمان", 16}, {"واحد", 14}, {"مدیر پروژه", 16}, {"مشتری", 16}, {"وضعیت", 10},
			{"شروع", 11}, {"پایان", 11}, {"کل تسک", 9}, {"انجام‌شده", 9}, {"معوق", 8}, {"پیشرفت ٪", 9}, {"بودجه (ریال)", 16}, {"دریافتی (ریال)", 16}}, rows, H{"جستجو": q(r, "q")}, nil, "Projects")
	}
	writeJSON(w, 200, items)
	return nil
}

func (s *Server) projectGet(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	m, err := s.projectVisible(r.Context(), u, id)
	if err != nil {
		return err
	}
	writeJSON(w, 200, m)
	return nil
}

var keyRe = regexp.MustCompile(`^[A-Z][A-Z0-9]{1,9}$`)

func (s *Server) projectSave(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Key         string `json:"key"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Methodology string `json:"methodology"`
		Status      string `json:"status"`
		OrgID       int64  `json:"org_id"`
		UnitID      int64  `json:"unit_id"`
		ManagerID   int64  `json:"manager_id"`
		CustomerID  int64  `json:"customer_id"`
		RepoURL     string `json:"repo_url"`
		Budget      int64  `json:"budget"`
		StartDate   string `json:"start_date"`
		EndDate     string `json:"end_date"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	if !u.Is(SA) {
		in.OrgID = u.OrgID
	}
	if u.Is(PM) && in.ManagerID == 0 {
		in.ManagerID = u.ID
	}
	errs := map[string]string{}
	in.Key = strings.ToUpper(strings.TrimSpace(in.Key))
	if strings.TrimSpace(in.Name) == "" {
		errs["name"] = "نام پروژه لازم است."
	}
	if in.OrgID == 0 {
		errs["org_id"] = "سازمان را انتخاب کنید."
	}
	if in.Methodology != "kanban" {
		in.Methodology = "scrum"
	}
	if _, ok := ProjectStatusLabels[in.Status]; !ok {
		in.Status = "active"
	}
	sd := optDate(in.StartDate, "start_date", errs)
	ed := optDate(in.EndDate, "end_date", errs)
	for field, id := range map[string]int64{"manager_id": in.ManagerID, "customer_id": in.CustomerID} {
		if id == 0 {
			continue
		}
		var o *int64
		var role string
		if dbQueryRow(ctx, s.DB, `SELECT org_id, role FROM users WHERE id=?/*$1*/`, id).Scan(&o, &role); !is(o, in.OrgID) ||
			(field == "customer_id" && role != CUS) || (field == "manager_id" && role == CUS) {
			errs[field] = "کاربر انتخاب‌شده برای این نقش معتبر نیست."
		}
	}
	if r.Method == http.MethodPost && !keyRe.MatchString(in.Key) {
		errs["key"] = "کلید ۲ تا ۱۰ حرف بزرگ لاتین/عدد است و با حرف شروع می‌شود؛ مثل CRM."
	}
	if len(errs) > 0 {
		return FieldErr(errs)
	}
	if r.Method == http.MethodPost {
		res, err := dbExec(ctx, s.DB, `INSERT INTO projects(org_id, unit_id, key, name, description, methodology, status, manager_id, customer_id, repo_url, budget, start_date, end_date)
			VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/,?/*$9*/,?/*$10*/,?/*$11*/,?/*$12*/,?/*$13*/)`, in.OrgID, nzID(in.UnitID), in.Key, strings.TrimSpace(in.Name), in.Description,
			in.Methodology, in.Status, nzID(in.ManagerID), nzID(in.CustomerID), in.RepoURL, in.Budget, sd, ed)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		if in.ManagerID != 0 && in.ManagerID != u.ID {
			s.notify(ctx, in.ManagerID, "شما مدیر پروژه «"+in.Name+"» شدید.", fmt.Sprintf("/projects/%d", id))
		}
		writeJSON(w, 201, H{"id": id})
		return nil
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if _, err := s.projectVisible(ctx, u, id); err != nil {
		return err
	}
	_, err = dbExec(ctx, s.DB, `UPDATE projects SET unit_id=?/*$2*/, name=?/*$3*/, description=?/*$4*/, methodology=?/*$5*/, status=?/*$6*/, manager_id=?/*$7*/, customer_id=?/*$8*/, repo_url=?/*$9*/, budget=?/*$10*/, start_date=?/*$11*/, end_date=?/*$12*/ WHERE id=?/*$1*/`,
		id, nzID(in.UnitID), strings.TrimSpace(in.Name), in.Description, in.Methodology, in.Status, nzID(in.ManagerID), nzID(in.CustomerID), in.RepoURL, in.Budget, sd, ed)
	if err != nil {
		return err
	}
	writeJSON(w, 200, H{"ok": true})
	return nil
}

func (s *Server) projectDelete(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	proj, err := s.projectVisible(r.Context(), u, id)
	if err != nil {
		return err
	}
	if _, err := dbExec(r.Context(), s.DB, `DELETE FROM projects WHERE id=?/*$1*/`, id); err != nil {
		return err
	}
	// Clean up notifications pointing to this deleted project.
	dbExec(r.Context(), s.DB, `DELETE FROM notifications WHERE link=?/*$1*/ OR link LIKE ?/*$2*/`, fmt.Sprintf("/projects/%d", id), fmt.Sprintf("/projects/%d/%%", id))
	s.audit(r, u, "project", "حذف پروژه", "project", fmt.Sprint(proj["key"]), fmt.Sprint(proj["name"]))
	w.WriteHeader(204)
	return nil
}
