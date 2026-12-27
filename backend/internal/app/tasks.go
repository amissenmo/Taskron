package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"database/sql"
	"github.com/go-chi/chi/v5"
)

// taskScope limits tasks to what each role may see.
func taskScope(wh *Where, u *User, alias string) {
	a := alias + "."
	switch u.Role {
	case SA:
	case OM, PM, SV:
		wh.Add(a+"org_id=?", u.OrgID)
	case SUP:
		wh.Add(a+"org_id=? AND ("+a+"source IN ('ticket','customer') OR "+a+"assignee_id=? OR "+a+"creator_id=? OR "+a+"current_holder_id=? OR "+a+"parent_id IN (SELECT id FROM tasks WHERE assignee_id=?))", u.OrgID, u.ID, u.ID, u.ID, u.ID)
	case DEV:
		wh.Add("("+a+"assignee_id=? OR "+a+"creator_id=? OR "+a+"current_holder_id=? OR "+a+"parent_id IN (SELECT id FROM tasks WHERE assignee_id=?))", u.ID, u.ID, u.ID, u.ID)
	case CUS:
		wh.Add("("+a+"creator_id=? OR "+a+"parent_id IN (SELECT id FROM tasks WHERE creator_id=?))", u.ID, u.ID)
	default:
		wh.Add("FALSE")
	}
}

const taskCols = `t.id, t.key, t.title, t.type, t.category, t.status, t.priority, t.source, t.parent_id, t.org_id,
	t.project_id, p.key AS project_key, p.name AS project_name,
	COALESCE(t.assignee_id, pt.assignee_id) AS assignee_id,
	COALESCE(a.full_name, pa.full_name) AS assignee,
	t.creator_id, c.full_name AS creator, c.role AS creator_role,
	CASE WHEN t.assignee_id IS NULL AND pt.assignee_id IS NOT NULL THEN pt.assignee_id ELSE t.current_holder_id END AS current_holder_id,
	CASE WHEN t.assignee_id IS NULL AND pa.full_name IS NOT NULL THEN pa.full_name ELSE h.full_name END AS holder,
	COALESCE(t.current_unit_id, a.unit_id, pt.current_unit_id, pa.unit_id) AS current_unit_id,
	COALESCE(un.name, aun.name, pun.name, paun.name) AS unit,
	COALESCE(t.due_date, pt.due_date) AS due_date, t.estimate_hours AS estimate_hours, t.spent_hours AS spent_hours,
	t.rating, t.rated_by, t.created_at, t.updated_at, t.completed_at, t.ticket_id,
	(COALESCE(t.due_date, pt.due_date) < CURRENT_DATE AND t.status NOT IN ('done','rejected')) AS is_overdue,
	GREATEST(DATEDIFF(CURRENT_DATE, COALESCE(t.due_date, pt.due_date)), 0) AS overdue_days,
	(SELECT count(*) FROM tasks s WHERE s.parent_id=t.id) AS subtask_count,
	(SELECT count(*) FROM tasks s WHERE s.parent_id=t.id AND s.status='done') AS subtask_done,
	(SELECT count(*) FROM task_attachments a WHERE a.task_id=t.id) AS attach_count`

const taskJoins = `FROM tasks t LEFT JOIN projects p ON p.id=t.project_id
	LEFT JOIN tasks pt ON pt.id=t.parent_id
	LEFT JOIN users a ON a.id=t.assignee_id
	LEFT JOIN users pa ON pa.id=pt.assignee_id
	LEFT JOIN users c ON c.id=t.creator_id
	LEFT JOIN users h ON h.id=t.current_holder_id
	LEFT JOIN units un ON un.id=t.current_unit_id
	LEFT JOIN units aun ON aun.id=a.unit_id
	LEFT JOIN units pun ON pun.id=pt.current_unit_id
	LEFT JOIN units paun ON paun.id=pa.unit_id`

func labelTask(m map[string]any) {
	m["status_label"] = TaskStatusLabels[fmt.Sprint(m["status"])]
	m["priority_label"] = PriorityLabels[fmt.Sprint(m["priority"])]
	m["type_label"] = TaskTypeLabels[fmt.Sprint(m["type"])]
}

func (s *Server) taskFilters(r *http.Request, u *User) (*Where, H) {
	wh := &Where{}
	wh.Add("t.deleted_at IS NULL")
	taskScope(wh, u, "t")
	applied := H{}
	if v := NormalizeFA(q(r, "q")); v != "" {
		for _, word := range strings.Fields(v) {
			pat := "%" + word + "%"
			wh.Add("(t.search_text LIKE ? OR t.key LIKE ? OR t.title LIKE ? OR t.category LIKE ? OR t.description LIKE ? OR COALESCE(p.name,'') LIKE ? OR COALESCE(a.full_name,'') LIKE ? OR COALESCE(h.full_name,'') LIKE ? OR COALESCE(c.full_name,'') LIKE ?)", pat, pat, pat, pat, pat, pat, pat, pat, pat)
		}
		applied["جستجو"] = q(r, "q")
	}
	multi := []struct{ key, col, label string }{{"status", "t.status", "وضعیت"}, {"priority", "t.priority", "اولویت"},
		{"type", "t.type", "نوع"}, {"source", "t.source", "منبع"}}
	for _, f := range multi {
		if v := qList(r, f.key); len(v) > 0 {
			wh.Add(f.col+" IN (?)", v)
			applied[f.label] = strings.Join(v, "، ")
		}
	}
	ids := []struct{ key, col, label string }{{"project", "t.project_id", "پروژه"}, {"assignee", "t.assignee_id", "مسئول"},
		{"creator", "t.creator_id", "ایجادکننده"}, {"unit", "t.current_unit_id", "واحد"}, {"holder", "t.current_holder_id", "در دست"}, {"org", "t.org_id", "سازمان"}}
	for _, f := range ids {
		if v := q(r, f.key); v != "" {
			wh.Add(f.col+"=?", v)
			applied[f.label] = v
		}
	}
	if v := q(r, "category"); v != "" {
		wh.Add("t.category=?", v)
		applied["موضوع"] = v
	}
	switch q(r, "level") {
	case "top":
		wh.Add("t.parent_id IS NULL")
	case "sub":
		wh.Add("t.parent_id IS NOT NULL")
	}
	switch q(r, "state") {
	case "open":
		wh.Add("t.status NOT IN ('done','rejected')")
		applied["وضعیت زمانی"] = "باز"
	case "overdue":
		wh.Add("t.status NOT IN ('done','rejected') AND t.due_date < CURRENT_DATE")
		applied["وضعیت زمانی"] = "معوق"
	case "soon":
		wh.Add("t.status NOT IN ('done','rejected') AND t.due_date BETWEEN CURRENT_DATE AND DATE_ADD(CURRENT_DATE, INTERVAL 3 DAY)")
		applied["وضعیت زمانی"] = "ددلاین نزدیک"
	case "unassigned":
		wh.Add("t.assignee_id IS NULL AND t.status NOT IN ('done','rejected')")
		applied["وضعیت زمانی"] = "بدون مسئول"
	}
	// A super admin may open any employee's inbox from Users & Roles. It
	// replaces the "mine" filter so the admin's own inbox is not intersected.
	if v := qInt(r, "inbox_for", 0); v > 0 && u.Is(SA) {
		wh.Add("(t.current_holder_id=? OR t.assignee_id=? OR (t.parent_id IS NOT NULL AND t.assignee_id IS NULL AND t.current_holder_id IS NULL AND t.parent_id IN (SELECT id FROM tasks WHERE current_holder_id=? OR assignee_id=?))) AND t.status NOT IN ('done','rejected')", int64(v), int64(v), int64(v), int64(v))
		applied["کارتابل"] = v
	} else {
		switch q(r, "mine") {
		case "1", "assigned":
			wh.Add("t.assignee_id=?", u.ID)
			applied["فقط من"] = "مسئول"
		case "created":
			wh.Add("t.creator_id=?", u.ID)
		case "inbox":
			if u.IsManager() {
				wh.Add("(t.assignee_id=? OR (t.current_holder_id=? AND t.creator_id<>?)) AND t.status NOT IN ('done','rejected')", u.ID, u.ID, u.ID)
			} else {
				wh.Add("(t.current_holder_id=? OR t.assignee_id=? OR (t.parent_id IS NOT NULL AND t.assignee_id IS NULL AND t.current_holder_id IS NULL AND t.parent_id IN (SELECT id FROM tasks WHERE current_holder_id=? OR assignee_id=?))) AND t.status NOT IN ('done','rejected')", u.ID, u.ID, u.ID, u.ID)
			}
		}
	}
	for _, d := range []struct{ key, cond, label string }{{"due_from", "t.due_date >= ?", "ددلاین از"}, {"due_to", "t.due_date <= ?", "ددلاین تا"},
		{"from", "t.created_at >= ?", "ایجاد از"}, {"to", "t.created_at < ? + INTERVAL 1 DAY", "ایجاد تا"}} {
		if v := q(r, d.key); v != "" {
			if t, err := ParseJalali(v); err == nil {
				wh.Add(d.cond, t)
				applied[d.label] = v
			}
		}
	}
	return wh, applied
}

func taskOrder(r *http.Request) string {
	switch q(r, "sort") {
	case "due":
		return "(t.due_date IS NULL), t.due_date ASC, t.id DESC"
	case "priority":
		return "FIELD(t.priority,'critical','high','medium','low'), (t.due_date IS NULL), t.due_date"
	case "updated":
		return "t.updated_at DESC"
	case "key":
		return "t.id ASC"
	}
	return "t.created_at DESC, t.id DESC"
}

func (s *Server) taskList(w http.ResponseWriter, r *http.Request, u *User) error {
	wh, applied := s.taskFilters(r, u)
	base := taskJoins + " WHERE " + wh.SQL()
	if wantsExcel(r) {
		items, err := s.list(r.Context(), fmt.Sprintf("SELECT %s %s ORDER BY %s LIMIT %d", taskCols, base, taskOrder(r), s.Cfg.ExportMaxRows), wh.Args...)
		if err != nil {
			return err
		}
		rows := [][]any{}
		for _, m := range items {
			labelTask(m)
			parent := ""
			if m["parent_id"] != nil {
				parent = "زیرتسک"
			}
			rows = append(rows, []any{m["key"], m["title"], m["type_label"], parent, m["category"], m["project_name"], m["creator"], m["assignee"], m["holder"],
				m["status_label"], m["priority_label"], m["created_at"], m["due_date"], m["completed_at"], m["overdue_days"], m["estimate_hours"], m["spent_hours"]})
		}
		return s.excel(w, r, u, "گزارش تسک‌ها", []Col{{"کلید", 11}, {"عنوان", 38}, {"نوع", 11}, {"سطح", 8}, {"موضوع", 12}, {"پروژه", 18}, {"ایجادکننده", 16},
			{"مسئول", 16}, {"در دست", 16}, {"وضعیت", 14}, {"اولویت", 8}, {"ایجاد", 16}, {"ددلاین", 11}, {"اتمام", 16}, {"روز تأخیر", 9}, {"تخمین", 8}, {"صرف‌شده", 8}},
			rows, applied, nil, "Tasks")
	}
	res, err := s.page(r, taskCols, base, taskOrder(r), wh.Args, 25)
	if err != nil {
		return err
	}
	for _, m := range res["results"].([]map[string]any) {
		labelTask(m)
	}
	res["applied"] = applied
	writeJSON(w, 200, res)
	return nil
}

type taskRow struct {
	ID, OrgID                       int64
	ProjectID, ParentID             *int64
	Key, Title, Status, Source      string
	CreatorID, AssigneeID, HolderID *int64
}

func (s *Server) findTask(ctx context.Context, u *User, key string) (*taskRow, error) {
	wh := &Where{}
	wh.Add("t.key=?", key)
	taskScope(wh, u, "t")
	t := &taskRow{}
	err := dbQueryRow(ctx, s.DB, `SELECT t.id, t.org_id, t.project_id, t.parent_id, t.key, t.title, t.status, t.source, t.creator_id, t.assignee_id, t.current_holder_id
		FROM tasks t WHERE `+wh.SQL(), wh.Args...).Scan(&t.ID, &t.OrgID, &t.ProjectID, &t.ParentID, &t.Key, &t.Title, &t.Status, &t.Source, &t.CreatorID, &t.AssigneeID, &t.HolderID)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return t, err
}

func is(p *int64, id int64) bool { return p != nil && *p == id }

// actions computes what this user may do on the task; the UI shows exactly these buttons.
func taskActions(u *User, t *taskRow) H {
	mgr := u.IsManager()
	creatorNew := is(t.CreatorID, u.ID) && t.Status == "new"
	devSubtaskWork := u.Role == DEV && t.ParentID != nil
	canWork := u.Role != CUS && (is(t.AssigneeID, u.ID) || is(t.HolderID, u.ID) || devSubtaskWork)
	statuses := []string{}
	switch {
	case mgr:
		statuses = TaskStatuses
	case canWork:
		statuses = append([]string{t.Status}, WorkerMoves[t.Status]...)
	case creatorNew:
		statuses = []string{"new", "rejected"}
	}
	refer := false
	switch u.Role {
	case SA, OM, PM, SV:
		refer = t.Status != "done"
	case SUP:
		refer = t.Status != "done"
	case CUS:
		refer = is(t.CreatorID, u.ID) && (t.Status == "new" || t.Status == "rejected")
	}
	return H{
		"edit":     mgr || creatorNew,
		"assign":   mgr,
		"refer":    refer,
		"delete":   mgr || creatorNew,
		"subtask":  t.Status != "done" && t.Status != "rejected",
		"internal": u.Role != CUS,
		"resolve":  mgr || canWork,
		"statuses": choices(TaskStatusLabels, statuses),
	}
}

func (s *Server) taskGet(w http.ResponseWriter, r *http.Request, u *User) error {
	t, err := s.findTask(r.Context(), u, chi.URLParam(r, "key"))
	if err != nil {
		return err
	}
	ctx := r.Context()
	m, err := s.one(ctx, "SELECT "+taskCols+", t.description, t.resolution, t.sub_description "+taskJoins+" WHERE t.id=?/*$1*/", t.ID)
	if err != nil {
		return err
	}
	labelTask(m)
	if t.ParentID != nil {
		m["parent"], _ = s.one(ctx, `SELECT id, key, title, status FROM tasks WHERE id=?/*$1*/`, *t.ParentID)
		if m["assignee"] == nil || fmt.Sprint(m["assignee"]) == "" {
			if pInfo, err := s.one(ctx, `SELECT a.full_name AS assignee, h.full_name AS holder, COALESCE(un.name, aun.name) AS unit
				FROM tasks pt
				LEFT JOIN users a ON a.id=pt.assignee_id
				LEFT JOIN users h ON h.id=pt.current_holder_id
				LEFT JOIN units un ON un.id=pt.unit_id
				LEFT JOIN units aun ON aun.id=a.unit_id
				WHERE pt.id=?/*$1*/`, *t.ParentID); err == nil {
				if pInfo["assignee"] != nil && fmt.Sprint(pInfo["assignee"]) != "" {
					m["assignee"] = pInfo["assignee"]
					m["holder"] = pInfo["assignee"]
				} else if pInfo["holder"] != nil && fmt.Sprint(pInfo["holder"]) != "" {
					m["holder"] = pInfo["holder"]
				}
				if (m["unit"] == nil || fmt.Sprint(m["unit"]) == "") && pInfo["unit"] != nil {
					m["unit"] = pInfo["unit"]
				}
			}
		}
	}
	if m["unit"] == nil || fmt.Sprint(m["unit"]) == "" {
		uid := t.AssigneeID
		if uid == nil {
			uid = t.HolderID
		}
		if uid != nil {
			var uName string
			if dbQueryRow(ctx, s.DB, `SELECT un.name FROM users u JOIN units un ON un.id=u.unit_id WHERE u.id=?/*$1*/`, *uid).Scan(&uName) == nil && uName != "" {
				m["unit"] = uName
			}
		}
	}
	subs, err := s.list(ctx, "SELECT "+taskCols+", t.description, t.sub_description, t.resolution "+taskJoins+" WHERE t.parent_id=?/*$1*/ ORDER BY t.id", t.ID)
	if err != nil {
		return err
	}
	for _, x := range subs {
		labelTask(x)
		if (x["assignee"] == nil || fmt.Sprint(x["assignee"]) == "") && m["assignee"] != nil && fmt.Sprint(m["assignee"]) != "" {
			x["assignee"] = m["assignee"]
			x["holder"] = m["assignee"]
		}
		if (x["unit"] == nil || fmt.Sprint(x["unit"]) == "") && m["unit"] != nil && fmt.Sprint(m["unit"]) != "" {
			x["unit"] = m["unit"]
		}
	}
	attachments, _ := s.list(ctx, `SELECT a.id, a.filename, a.content_type, a.size_bytes, a.kind, a.note, a.created_at,
		us.full_name AS uploader, (a.uploader_id = ?/*$2*/) AS is_owner
		FROM task_attachments a LEFT JOIN users us ON us.id=a.uploader_id
		WHERE a.task_id=?/*$1*/ ORDER BY a.created_at`, t.ID, u.ID)
	for _, x := range attachments {
		x["can_edit"] = u.Is(Managers...) || (u.Role == DEV && t.ParentID != nil) || toInt64(x["is_owner"]) == 1 || is(t.AssigneeID, u.ID) || is(t.HolderID, u.ID)
	}
	refs, _ := s.list(ctx, `SELECT r.id, r.note, r.created_at, r.from_user AS from_user_id, f.full_name AS from_user, f.role AS from_role,
		r.to_user AS to_user_id, tu.full_name AS to_user, tu.role AS to_role,
		COALESCE(un.name, tun.name) AS to_unit
		FROM task_referrals r LEFT JOIN users f ON f.id=r.from_user LEFT JOIN users tu ON tu.id=r.to_user
		LEFT JOIN units un ON un.id=r.to_unit LEFT JOIN units tun ON tun.id=tu.unit_id
		WHERE r.task_id=?/*$1*/ ORDER BY r.created_at`, t.ID)
	for _, x := range refs {
		x["from_role"] = RoleLabels[fmt.Sprint(x["from_role"])]
		x["to_role"] = RoleLabels[fmt.Sprint(x["to_role"])]
	}
	cq := `SELECT c.id, c.body, c.internal, c.created_at, u.full_name AS author, u.role AS author_role FROM task_comments c LEFT JOIN users u ON u.id=c.author_id WHERE c.task_id=?/*$1*/
		AND NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=?/*$2*/ AND d.kind='task_comment' AND d.message_id=c.id)`
	if u.Role == CUS {
		cq += " AND NOT c.internal"
	}
	comments, _ := s.list(ctx, cq+" ORDER BY c.created_at", t.ID, u.ID)
	for _, x := range comments {
		x["author_role"] = RoleLabels[fmt.Sprint(x["author_role"])]
	}
	hist, _ := s.list(ctx, `SELECT h.field, h.old_value AS old, h.new_value AS new, h.created_at, u.full_name AS user FROM task_history h LEFT JOIN users u ON u.id=h.user_id WHERE h.task_id=?/*$1*/ ORDER BY h.created_at DESC LIMIT 60`, t.ID)
	points, _ := s.one(ctx, `SELECT COALESCE(sum(points),0) AS total, count(*) AS n FROM staff_points WHERE task_id=?/*$1*/`, t.ID)
	pointRows, _ := s.list(ctx, `SELECT p.id, p.points, p.note, p.created_at, u.full_name AS by FROM staff_points p LEFT JOIN users u ON u.id=p.awarded_by
		WHERE p.task_id=?/*$1*/ ORDER BY p.created_at DESC LIMIT 20`, t.ID)
	m["description_html"] = nil
	writeJSON(w, 200, H{"task": m, "subtasks": subs, "referrals": refs, "comments": comments, "history": hist,
		"attachments": attachments,
		"points":      points, "point_rows": pointRows, "can_score": canScore(u), "actions": taskActions(u, t)})
	return nil
}

type taskIn struct {
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Type          string   `json:"type"`
	Category      string   `json:"category"`
	Priority      string   `json:"priority"`
	Status        string   `json:"status"`
	ProjectID     *int64   `json:"project_id"`
	ParentKey     string   `json:"parent_key"`
	AssigneeID    int64    `json:"assignee_id"`
	ReferToID     int64    `json:"refer_to_id"` // customer / support: the supervisor to send it to
	UnitID        int64    `json:"unit_id"`
	DueDate       string   `json:"due_date"`
	EstimateHours *float64 `json:"estimate_hours"`
	SpentHours    *float64 `json:"spent_hours"`
	Resolution    *string  `json:"resolution"`
	TicketID      int64    `json:"ticket_id"`
	Rating        *int     `json:"rating"`   // creator's 1-5 star rating of the task
	Subtasks      []string `json:"subtasks"` // titles of subtasks created together with the task
	// SubtaskDetails lets the client send a description with every subtask title.
	SubtaskDetails []struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	} `json:"subtask_details"`
	SubtaskUpdates []taskSubtaskUpdate `json:"subtask_updates"`
	SubDescription string              `json:"sub_description"` // description of this task when it is itself a subtask
}

type taskSubtaskUpdate struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (s *Server) nextTaskKey(ctx context.Context, tx *sql.Tx, projectID *int64, id int64) (string, error) {
	if projectID == nil {
		return fmt.Sprintf("TSK-%d", id), nil
	}
	var key string
	var n int
	if _, err := dbExec(ctx, tx, `UPDATE projects SET task_counter=task_counter+1 WHERE id=?/*$1*/`, *projectID); err != nil {
		return "", err
	}
	err := dbQueryRow(ctx, tx, `SELECT key, task_counter FROM projects WHERE id=?/*$1*/`, *projectID).Scan(&key, &n)
	return fmt.Sprintf("%s-%d", key, n), err
}

// subtaskKey builds a child identifier from its parent: RAG-21 -> RAG-21-1.
func subtaskKey(parentKey string, n int) string {
	return fmt.Sprintf("%s-%d", parentKey, n)
}

// nextSubtaskKey numbers children under one parent without touching the
// project's top-level counter. The parent row lock serializes concurrent adds.
func (s *Server) nextSubtaskKey(ctx context.Context, tx *sql.Tx, parentID int64, parentKey string) (string, error) {
	var locked int64
	if err := dbQueryRow(ctx, tx, `SELECT id FROM tasks WHERE id=?/*$1*/ FOR UPDATE`, parentID).Scan(&locked); err != nil {
		return "", err
	}
	var max int
	if err := dbQueryRow(ctx, tx, `SELECT COALESCE(MAX(CAST(SUBSTRING_INDEX(`+"`key`"+`, '-', -1) AS UNSIGNED)), 0)
		FROM tasks WHERE parent_id=?/*$1*/ AND `+"`key`"+` LIKE ?/*$2*/`, parentID, parentKey+"-%").Scan(&max); err != nil {
		return "", err
	}
	return subtaskKey(parentKey, max+1), nil
}

func (s *Server) taskCreate(w http.ResponseWriter, r *http.Request, u *User) error {
	var in taskIn
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	errs := map[string]string{}
	in.Title = strings.TrimSpace(in.Title)
	projectInput := int64(0)
	if in.ProjectID != nil {
		projectInput = *in.ProjectID
	}
	if in.Title == "" {
		errs["title"] = "عنوان لازم است."
	}
	if _, ok := TaskTypeLabels[in.Type]; !ok {
		in.Type = "task"
	}
	if _, ok := PriorityLabels[in.Priority]; !ok {
		in.Priority = "medium"
	}
	rating := 0
	if in.Rating != nil {
		rating = *in.Rating
		if rating < 0 || rating > 5 {
			errs["rating"] = "امتیاز تسک باید بین ۰ تا ۵ ستاره باشد."
		}
	}
	due := optDate(in.DueDate, "due_date", errs)
	var parent *taskRow
	orgID := u.OrgID
	var projectID *int64
	if in.ParentKey != "" { // subtask: any role that can see the parent
		p, err := s.findTask(ctx, u, in.ParentKey)
		if err != nil {
			return Bad("تسک والد یافت نشد یا به آن دسترسی ندارید.")
		}
		if p.Status == "done" || p.Status == "rejected" {
			return Bad("به تسک بسته‌شده نمی‌توان زیرتسک اضافه کرد.")
		}
		var grandParent *int64
		if err := dbQueryRow(ctx, s.DB, `SELECT parent_id FROM tasks WHERE id=?/*$1*/`, p.ID).Scan(&grandParent); err == nil && grandParent != nil {
			return Err(422, "امکان ایجاد زیرتسک داخل یک زیرتسک وجود ندارد؛ عمق مجاز یک سطح است.")
		}
		parent, orgID, projectID = p, p.OrgID, p.ProjectID
	} else {
		if !u.Is(SA, OM, PM, SV, SUP, CUS) {
			return Err(403, "مهندس نرم‌افزار فقط زیرتسک تعریف می‌کند؛ تسک اصلی را مدیر پروژه، ناظر یا مشتری تعریف می‌کند.")
		}
		if projectInput == 0 {
			errs["project_id"] = "انتخاب پروژه الزامی است."
		} else {
			var po int64
			var cust *int64
			if err := dbQueryRow(ctx, s.DB, `SELECT org_id, customer_id FROM projects WHERE id=?/*$1*/`, projectInput).Scan(&po, &cust); err != nil {
				errs["project_id"] = "پروژه معتبر نیست."
			} else if !u.Is(SA) && po != u.OrgID {
				errs["project_id"] = "پروژه متعلق به سازمان شما نیست."
			} else if u.Is(CUS) && !is(cust, u.ID) {
				errs["project_id"] = "این پروژه متعلق به شما نیست."
			} else {
				orgID = po
				pid := projectInput
				projectID = &pid
			}
		}
	}
	if orgID == 0 {
		errs["project_id"] = "برای مدیر ارشدی انتخاب پروژه لازم است تا سازمان مشخص شود."
	}
	if len(errs) > 0 {
		return FieldErr(errs)
	}
	status, source := "new", "internal"
	var assignee, holder, unit any = nil, nil, nil
	switch {
	case u.Is(CUS):
		source = "customer"
	case in.TicketID != 0:
		source = "ticket"
	}
	if parent != nil && parent.Source != "internal" && source == "internal" {
		source = parent.Source
	}
	if u.IsManager() && in.AssigneeID != 0 {
		if err := s.sameOrgUser(ctx, in.AssigneeID, orgID); err != nil {
			return err
		}
		assignee, holder, status = in.AssigneeID, in.AssigneeID, "todo"
	} else if parent != nil && !u.IsManager() && !u.Is(CUS) {
		assignee, holder, status = u.ID, u.ID, "todo" // a worker's own subtask
	}
	if in.ReferToID != 0 && assignee == nil {
		if err := s.checkReferTarget(ctx, u, orgID, in.ReferToID); err != nil {
			return err
		}
		holder = in.ReferToID
	}
	if u.Is(CUS) && holder == nil && parent == nil { // a customer request always lands with a supervisor
		var sv int64
		if dbQueryRow(ctx, s.DB, `SELECT id FROM users WHERE org_id=?/*$1*/ AND role='supervisor' AND active ORDER BY id LIMIT 1`, orgID).Scan(&sv) == nil {
			holder = sv
		}
	}
	if in.UnitID != 0 {
		unit = in.UnitID
	}
	var ticket any
	if in.TicketID != 0 {
		ticket = in.TicketID
	}
	var parentID any
	if parent != nil {
		parentID = parent.ID
	}
	var ratedBy any
	if rating > 0 {
		ratedBy = u.ID
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var key string
	if parent != nil {
		key, err = s.nextSubtaskKey(ctx, tx, parent.ID, parent.Key)
	} else {
		key, err = s.nextTaskKey(ctx, tx, projectID, 0)
	}
	if err != nil {
		return err
	}
	res, err := dbExec(ctx, tx, `INSERT INTO tasks(org_id, project_id, parent_id, key, title, description, type, category, status, priority, source, ticket_id,
		creator_id, assignee_id, current_holder_id, current_unit_id, due_date, estimate_hours, rating, rated_by, search_text)
		VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/,?/*$9*/,?/*$10*/,?/*$11*/,?/*$12*/,?/*$13*/,?/*$14*/,?/*$15*/,?/*$16*/,?/*$17*/,?/*$18*/,?/*$19*/,?/*$20*/,?/*$21*/)`,
		orgID, projectID, parentID, key, in.Title, in.Description, in.Type, strings.TrimSpace(in.Category), status, in.Priority, source, ticket,
		u.ID, assignee, holder, unit, due, in.EstimateHours, rating, ratedBy, NormalizeFA(key+" "+in.Title+" "+in.Category+" "+in.Description))
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	if projectID == nil && parent == nil {
		key = fmt.Sprintf("TSK-%d", id)
		if _, err := dbExec(ctx, tx, `UPDATE tasks SET key=?/*$2*/, search_text=?/*$3*/ WHERE id=?/*$1*/`, id, key, NormalizeFA(key+" "+in.Title+" "+in.Category+" "+in.Description)); err != nil {
			return err
		}
	}
	dbExec(ctx, tx, `INSERT INTO task_history(task_id, user_id, field, new_value) VALUES (?/*$1*/,?/*$2*/,'ایجاد',?/*$3*/)`, id, u.ID, truncate(in.Title, 250))
	// subtasks typed next to the task are created in the same transaction
	createdSubs := 0
	subDesc := map[string]string{}
	for _, sd := range in.SubtaskDetails {
		if t := strings.TrimSpace(sd.Title); t != "" {
			subDesc[t] = strings.TrimSpace(sd.Description)
		}
	}
	subTitles := append([]string{}, in.Subtasks...)
	for _, sd := range in.SubtaskDetails {
		if t := strings.TrimSpace(sd.Title); t != "" {
			found := false
			for _, e := range subTitles {
				if e == t {
					found = true
					break
				}
			}
			if !found {
				subTitles = append(subTitles, t)
			}
		}
	}
	for _, st := range subTitles {
		st = strings.TrimSpace(st)
		if st == "" || createdSubs >= 30 {
			continue
		}
		ckey, err := s.nextSubtaskKey(ctx, tx, id, key)
		if err != nil {
			return err
		}
		cstatus, cassignee, cholder := "new", assignee, holder
		if assignee != nil {
			cstatus, cassignee, cholder = "todo", assignee, holder
		} else if u.IsManager() { // fallback only when parent task has no assignee
			cstatus, cholder = "todo", u.ID
		}
		sdesc := subDesc[st]
		sres, err := dbExec(ctx, tx, `INSERT INTO tasks(org_id, project_id, parent_id, key, title, description, sub_description, type, category, status, priority, source, creator_id, assignee_id, current_holder_id, search_text)
			VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,'task',?/*$8*/,?/*$9*/,'medium',?/*$10*/,?/*$11*/,?/*$12*/,?/*$13*/,?/*$14*/)`,
			orgID, projectID, id, ckey, truncate(st, 250), "", sdesc, strings.TrimSpace(in.Category), cstatus, source, u.ID, cassignee, cholder,
			NormalizeFA(ckey+" "+st+" "+sdesc+" "+in.Category))
		if err != nil {
			return err
		}
		cid, err := sres.LastInsertId()
		if err != nil {
			return err
		}
		dbExec(ctx, tx, `INSERT INTO task_history(task_id, user_id, field, new_value) VALUES (?/*$1*/,?/*$2*/,'ایجاد زیرتسک',?/*$3*/)`, cid, u.ID, truncate(st, 250))
		createdSubs++
	}
	if holder != nil && assignee == nil {
		dbExec(ctx, tx, `INSERT INTO task_referrals(task_id, from_user, to_user, note) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,'ارجاع اولیه هنگام ثبت')`, id, u.ID, holder)
	}
	if in.TicketID != 0 {
		dbExec(ctx, tx, `UPDATE tickets SET task_id=?/*$2*/, updated_at=now() WHERE id=?/*$1*/ AND task_id IS NULL`, in.TicketID, id)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	link := "/tasks/" + key
	if h, ok := holder.(int64); ok && h != u.ID {
		s.notify(ctx, h, fmt.Sprintf("«%s» تسک %s (%s) را به شما ارجاع داد", u.FullName, key, truncate(in.Title, 50)), link)
	}
	if parent != nil && parent.AssigneeID != nil && *parent.AssigneeID != u.ID {
		s.notify(ctx, *parent.AssigneeID, fmt.Sprintf("«%s» زیرتسک جدید %s (%s) را برای تسک %s ثبت کرد", u.FullName, key, truncate(in.Title, 50), parent.Key), link)
	}
	s.audit(r, u, "task", "ایجاد تسک", "task", key, in.Title)
	writeJSON(w, 201, H{"id": id, "key": key})
	return nil
}

func (s *Server) sameOrgUser(ctx context.Context, userID, orgID int64) error {
	var o *int64
	var role string
	if err := dbQueryRow(ctx, s.DB, `SELECT org_id, role FROM users WHERE id=?/*$1*/ AND active`, userID).Scan(&o, &role); err != nil || !is(o, orgID) || role == CUS {
		return FieldErr(map[string]string{"assignee_id": "این کاربر عضو فعال همین سازمان نیست."})
	}
	return nil
}

func (s *Server) taskUpdate(w http.ResponseWriter, r *http.Request, u *User) error {
	t, err := s.findTask(r.Context(), u, chi.URLParam(r, "key"))
	if err != nil {
		return err
	}
	act := taskActions(u, t)
	var in taskIn
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	if len(in.SubtaskUpdates) > 0 && !u.IsManager() {
		return ErrForbidden
	}
	if in.Status != "" && !u.IsManager() {
		return ErrForbidden
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	before, err := oneWith(ctx, tx, `SELECT t.id, t.key, t.org_id, t.project_id, t.creator_id, t.assignee_id, t.current_holder_id, t.status,
		t.title, t.description, t.type, t.category, t.priority, t.due_date, t.estimate_hours AS est, t.spent_hours AS spent,
		t.rating, a.full_name AS assignee, t.resolution
		FROM tasks t LEFT JOIN users a ON a.id=t.assignee_id WHERE t.id=?/*$1*/ FOR UPDATE`, t.ID)
	if err != nil {
		return err
	}
	sets := &Where{}
	var cols []string
	set := func(col string, v any) { cols = append(cols, col+"="+sets.Next(v)) }
	errs := map[string]string{}
	projectID := toInt64(before["project_id"])
	projectChanged := false
	if act["edit"].(bool) {
		if strings.TrimSpace(in.Title) != "" {
			set("title", strings.TrimSpace(in.Title))
		}
		set("description", in.Description)
		if _, ok := TaskTypeLabels[in.Type]; ok {
			set("type", in.Type)
		}
		set("category", strings.TrimSpace(in.Category))
		if _, ok := PriorityLabels[in.Priority]; ok {
			set("priority", in.Priority)
		}
		set("due_date", optDate(in.DueDate, "due_date", errs))
		if in.ProjectID != nil && *in.ProjectID != projectID {
			if *in.ProjectID == 0 {
				if toInt64(before["parent_id"]) == 0 {
					errs["project_id"] = "انتخاب پروژه الزامی است."
				} else {
					set("project_id", nil)
					projectChanged = true
					projectID = 0
				}
			} else {
				var projectOrg int64
				if err := dbQueryRow(ctx, tx, `SELECT org_id FROM projects WHERE id=?/*$1*/`, *in.ProjectID).Scan(&projectOrg); err != nil || projectOrg != toInt64(before["org_id"]) {
					errs["project_id"] = "پروژه معتبر یا متعلق به همین سازمان نیست."
				} else {
					set("project_id", *in.ProjectID)
					projectChanged = true
					projectID = *in.ProjectID
				}
			}
		}
		if in.EstimateHours != nil && *in.EstimateHours < 0 {
			errs["estimate_hours"] = "تخمین ساعت نمی‌تواند منفی باشد."
		} else {
			set("estimate_hours", in.EstimateHours)
		}
		if in.Status != "" && in.Status != fmt.Sprint(before["status"]) {
			if _, ok := TaskStatusLabels[in.Status]; !ok {
				errs["status"] = "وضعیت تسک معتبر نیست."
			} else if in.Status == "done" {
				if err := ensureTaskCanComplete(ctx, tx, t.ID); err != nil {
					return err
				}
				set("status", in.Status)
				cols = append(cols, "completed_at=CASE WHEN "+sets.Next(in.Status)+"='done' THEN COALESCE(completed_at, now()) ELSE NULL END")
			} else {
				set("status", in.Status)
				cols = append(cols, "completed_at=NULL")
			}
		}
		if in.Rating != nil {
			if *in.Rating < 0 || *in.Rating > 5 {
				errs["rating"] = "امتیاز تسک باید بین ۰ تا ۵ ستاره باشد."
			} else {
				set("rating", *in.Rating)
				if *in.Rating > 0 {
					set("rated_by", u.ID)
				} else {
					set("rated_by", nil)
				}
			}
		}
	}
	if act["assign"].(bool) && in.AssigneeID != toInt64(before["assignee_id"]) {
		if in.AssigneeID == 0 {
			set("assignee_id", nil)
			set("current_holder_id", nil)
		} else {
			if err := s.sameOrgUser(ctx, in.AssigneeID, t.OrgID); err != nil {
				return err
			}
			set("assignee_id", in.AssigneeID)
			set("current_holder_id", in.AssigneeID)
			if fmt.Sprint(before["status"]) == "new" && (in.Status == "" || in.Status == fmt.Sprint(before["status"])) {
				set("status", "todo")
				cols = append(cols, "completed_at=NULL")
			}
		}
	}
	if act["resolve"].(bool) {
		if in.SpentHours != nil {
			if *in.SpentHours < 0 {
				errs["spent_hours"] = "زمان صرف‌شده نمی‌تواند منفی باشد."
			} else {
				set("spent_hours", *in.SpentHours)
			}
		}
		if in.Resolution != nil {
			set("resolution", *in.Resolution)
		}
	}
	if len(errs) > 0 {
		return FieldErr(errs)
	}
	if len(cols) == 0 && len(in.SubtaskUpdates) == 0 {
		return ErrForbidden
	}
	if len(cols) > 0 {
		query, args := taskUpdateStatement(cols, sets, t.ID)
		if _, err := dbExec(ctx, tx, query, args...); err != nil {
			return err
		}
	}
	var reindexSubtaskIDs []int64
	if projectChanged {
		reindexSubtaskIDs, err = syncTaskSubtaskProjects(ctx, tx, t.ID, projectID, u.ID)
		if err != nil {
			return err
		}
	}
	beforeSubs := make([]map[string]any, 0, len(in.SubtaskUpdates))
	afterSubs := make([]map[string]any, 0, len(in.SubtaskUpdates))
	seenSubs := make(map[int64]struct{}, len(in.SubtaskUpdates))
	for _, update := range in.SubtaskUpdates {
		if update.ID <= 0 {
			return FieldErr(map[string]string{"subtask_updates": "شناسه یکی از زیرتسک‌ها معتبر نیست."})
		}
		if _, exists := seenSubs[update.ID]; exists {
			return FieldErr(map[string]string{"subtask_updates": "یک زیرتسک بیش از یک بار ارسال شده است."})
		}
		seenSubs[update.ID] = struct{}{}
		subBefore, subAfter, err := s.updateTaskSubtask(ctx, tx, t.ID, update)
		if err != nil {
			return err
		}
		beforeSubs = append(beforeSubs, subBefore)
		afterSubs = append(afterSubs, subAfter)
	}
	after, err := oneWith(ctx, tx, `SELECT t.id, t.key, t.project_id, t.creator_id, t.assignee_id, t.current_holder_id, t.status, t.title, t.description,
		t.type, t.category, t.priority, t.due_date, t.estimate_hours AS est, t.spent_hours AS spent, t.rating,
		a.full_name AS assignee, t.resolution
		FROM tasks t LEFT JOIN users a ON a.id=t.assignee_id WHERE t.id=?/*$1*/`, t.ID)
	if err != nil {
		return err
	}
	labels := map[string]string{"title": "عنوان", "type": "نوع", "category": "موضوع", "priority": "اولویت", "status": "وضعیت", "project_id": "پروژه", "due_date": "ددلاین", "est": "تخمین", "spent": "زمان صرف‌شده", "rating": "امتیاز تسک", "assignee": "مسئول", "description": "شرح", "resolution": "راه‌حل"}
	if err := recordTaskChanges(ctx, tx, t.ID, u.ID, before, after, labels); err != nil {
		return err
	}
	for i := range beforeSubs {
		if err := recordTaskChanges(ctx, tx, toInt64(beforeSubs[i]["id"]), u.ID, beforeSubs[i], afterSubs[i], labels); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.reindexTask(ctx, t.ID)
	for _, id := range reindexSubtaskIDs {
		s.reindexTask(ctx, id)
	}
	s.notifyTaskEdit(r, u, before, after)
	if na := toInt64(after["assignee_id"]); na != 0 && na != toInt64(before["assignee_id"]) {
		s.notify(ctx, na, fmt.Sprintf("«%s» تسک %s (%s) را به شما محول کرد", u.FullName, t.Key, truncate(fmt.Sprint(after["title"]), 50)), "/tasks/"+t.Key)
	}
	for i := range afterSubs {
		s.reindexTask(ctx, toInt64(afterSubs[i]["id"]))
	}
	writeJSON(w, 200, H{"ok": true})
	return nil
}

func taskUpdateStatement(cols []string, sets *Where, taskID int64) (string, []any) {
	idParam := sets.Next(taskID)
	return fmt.Sprintf("UPDATE tasks SET %s, updated_at=now() WHERE id=%s", strings.Join(cols, ", "), idParam), sets.Args
}

func ensureTaskCanComplete(ctx context.Context, db sqlRunner, taskID int64) error {
	var open int
	if err := dbQueryRow(ctx, db, `SELECT count(*) FROM tasks WHERE parent_id=?/*$1*/ AND status NOT IN ('done','rejected')`, taskID).Scan(&open); err != nil {
		return err
	}
	if open > 0 {
		return Bad(fmt.Sprintf("این تسک %d زیرتسک باز دارد؛ ابتدا آن‌ها را ببندید.", open))
	}
	return nil
}

func syncTaskSubtaskProjects(ctx context.Context, tx *sql.Tx, parentID, projectID, userID int64) ([]int64, error) {
	var project any
	if projectID != 0 {
		project = projectID
	}
	frontier := []int64{parentID}
	seen := map[int64]struct{}{parentID: {}}
	changed := []int64{}
	for len(frontier) > 0 {
		wh := &Where{}
		wh.Add("parent_id IN (?)", frontier)
		rows, err := dbQuery(ctx, tx, `SELECT id, project_id FROM tasks WHERE `+wh.SQL()+` FOR UPDATE`, wh.Args...)
		if err != nil {
			return nil, err
		}
		items, err := rowsToMaps(rows)
		if err != nil {
			return nil, err
		}
		next := make([]int64, 0, len(items))
		for _, item := range items {
			id := toInt64(item["id"])
			if _, exists := seen[id]; exists {
				continue
			}
			seen[id] = struct{}{}
			next = append(next, id)
			oldProjectID := toInt64(item["project_id"])
			if oldProjectID == projectID {
				continue
			}
			if _, err := dbExec(ctx, tx, `UPDATE tasks SET project_id=?/*$2*/, updated_at=now() WHERE id=?/*$1*/`, id, project); err != nil {
				return nil, err
			}
			if _, err := dbExec(ctx, tx, `INSERT INTO task_history(task_id, user_id, field, old_value, new_value) VALUES (?/*$1*/,?/*$2*/,'پروژه',?/*$3*/,?/*$4*/)`,
				id, userID, fmt.Sprint(oldProjectID), fmt.Sprint(projectID)); err != nil {
				return nil, err
			}
			changed = append(changed, id)
		}
		frontier = next
	}
	return changed, nil
}

func (s *Server) updateTaskSubtask(ctx context.Context, tx *sql.Tx, parentID int64, in taskSubtaskUpdate) (map[string]any, map[string]any, error) {
	before, err := oneWith(ctx, tx, `SELECT t.id, t.key, t.title, COALESCE(NULLIF(t.description,''), t.sub_description) AS description, t.sub_description
		FROM tasks t WHERE t.id=?/*$1*/ AND t.parent_id=?/*$2*/ FOR UPDATE`, in.ID, parentID)
	if err != nil {
		return nil, nil, err
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, nil, FieldErr(map[string]string{"subtask_title": "عنوان زیرتسک لازم است."})
	}
	description := strings.TrimSpace(in.Description)
	sets := &Where{}
	cols := []string{
		"title=" + sets.Next(title),
		"description=" + sets.Next(description),
		"sub_description=" + sets.Next(description),
	}
	query, args := taskUpdateStatement(cols, sets, in.ID)
	if _, err := dbExec(ctx, tx, query, args...); err != nil {
		return nil, nil, err
	}
	after, err := oneWith(ctx, tx, `SELECT t.id, t.key, t.title, COALESCE(NULLIF(t.description,''), t.sub_description) AS description, t.sub_description
		FROM tasks t WHERE t.id=?/*$1*/`, in.ID)
	return before, after, err
}

func recordTaskChanges(ctx context.Context, tx *sql.Tx, taskID, userID int64, before, after map[string]any, labels map[string]string) error {
	for key, label := range labels {
		oldValue, newValue := fmt.Sprint(before[key]), fmt.Sprint(after[key])
		if oldValue == newValue {
			continue
		}
		switch key {
		case "status":
			oldValue, newValue = TaskStatusLabels[oldValue], TaskStatusLabels[newValue]
		case "description", "resolution":
			oldValue, newValue = "", "(به‌روز شد)"
		}
		if _, err := dbExec(ctx, tx, `INSERT INTO task_history(task_id, user_id, field, old_value, new_value) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/)`,
			taskID, userID, label, truncate(cleanNil(oldValue), 250), truncate(cleanNil(newValue), 250)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) notifyTaskEdit(r *http.Request, u *User, before, after map[string]any) {
	oldStatus, newStatus := fmt.Sprint(before["status"]), fmt.Sprint(after["status"])
	if oldStatus == newStatus {
		return
	}
	key := fmt.Sprint(after["key"])
	title := truncate(fmt.Sprint(after["title"]), 50)
	message := fmt.Sprintf("«%s» وضعیت تسک %s (%s) را از «%s» به «%s» تغییر داد", u.FullName, key, title, TaskStatusLabels[oldStatus], TaskStatusLabels[newStatus])
	seen := map[int64]struct{}{}
	for _, participant := range []any{after["creator_id"], after["assignee_id"], after["current_holder_id"]} {
		id := toInt64(participant)
		if id == 0 || id == u.ID {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		s.notify(r.Context(), id, message, "/tasks/"+key)
	}
	s.audit(r, u, "task", "تغییر وضعیت تسک", "task", key, TaskStatusLabels[oldStatus]+" → "+TaskStatusLabels[newStatus])
	if newStatus == "done" && oldStatus != "done" {
		task, err := s.findTask(r.Context(), u, key)
		if err == nil {
			target := u.ID
			if task.AssigneeID != nil {
				target = *task.AssigneeID
			} else if task.HolderID != nil {
				target = *task.HolderID
			}
			if err := s.awardTaskRating(r.Context(), r, task, target); err != nil {
				logger.Warn("task rating points", "err", err)
			}
			s.learnFromTask(r.Context(), task.ID)
		}
	}
}

func (s *Server) taskResolutionSave(w http.ResponseWriter, r *http.Request, u *User) error {
	t, err := s.findTask(r.Context(), u, chi.URLParam(r, "key"))
	if err != nil {
		return err
	}
	if !taskActions(u, t)["resolve"].(bool) {
		return ErrForbidden
	}
	var in struct {
		Resolution *string  `json:"resolution"`
		SpentHours *float64 `json:"spent_hours"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	if in.Resolution == nil {
		return FieldErr(map[string]string{"resolution": "راه‌حل لازم است."})
	}
	if in.SpentHours != nil && *in.SpentHours < 0 {
		return FieldErr(map[string]string{"spent_hours": "زمان صرف‌شده نمی‌تواند منفی باشد."})
	}

	ctx := r.Context()
	before, err := s.one(ctx, `SELECT resolution, spent_hours AS spent FROM tasks WHERE id=?/*$1*/`, t.ID)
	if err != nil {
		return err
	}
	if in.SpentHours == nil {
		_, err = dbExec(ctx, s.DB, `UPDATE tasks SET resolution=?/*$2*/, updated_at=now() WHERE id=?/*$1*/`, t.ID, *in.Resolution)
	} else {
		_, err = dbExec(ctx, s.DB, `UPDATE tasks SET resolution=?/*$2*/, spent_hours=?/*$3*/, updated_at=now() WHERE id=?/*$1*/`, t.ID, *in.Resolution, *in.SpentHours)
	}
	if err != nil {
		return err
	}

	if fmt.Sprint(before["resolution"]) != *in.Resolution {
		dbExec(ctx, s.DB, `INSERT INTO task_history(task_id, user_id, field, old_value, new_value) VALUES (?/*$1*/,?/*$2*/,'راه‌حل','','(به‌روز شد)')`, t.ID, u.ID)
	}
	if in.SpentHours != nil && fmt.Sprint(before["spent"]) != fmt.Sprint(*in.SpentHours) {
		dbExec(ctx, s.DB, `INSERT INTO task_history(task_id, user_id, field, old_value, new_value) VALUES (?/*$1*/,?/*$2*/,'زمان صرف‌شده',?/*$3*/,?/*$4*/)`,
			t.ID, u.ID, fmt.Sprint(before["spent"]), fmt.Sprint(*in.SpentHours))
	}
	writeJSON(w, 200, H{"ok": true})
	return nil
}

func cleanNil(s string) string {
	if s == "<nil>" {
		return "—"
	}
	return s
}

func (s *Server) reindexTask(ctx context.Context, id int64) {
	var key, title, cat, desc string
	if dbQueryRow(ctx, s.DB, `SELECT key, title, category, description FROM tasks WHERE id=?/*$1*/`, id).Scan(&key, &title, &cat, &desc) == nil {
		dbExec(ctx, s.DB, `UPDATE tasks SET search_text=?/*$2*/ WHERE id=?/*$1*/`, id, NormalizeFA(key+" "+title+" "+cat+" "+desc))
	}
}

func (s *Server) taskStatus(w http.ResponseWriter, r *http.Request, u *User) error {
	t, err := s.findTask(r.Context(), u, chi.URLParam(r, "key"))
	if err != nil {
		return err
	}
	var in struct {
		Status     string   `json:"status"`
		Resolution string   `json:"resolution"`
		Order      []string `json:"order"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	if _, ok := TaskStatusLabels[in.Status]; !ok {
		return Bad("وضعیت نامعتبر است.")
	}
	okMove := in.Status == t.Status
	for _, c := range taskActions(u, t)["statuses"].([]H) {
		if c["value"] == in.Status {
			okMove = true
		}
	}
	if !okMove {
		return Err(403, "شما اجازه این تغییر وضعیت را ندارید.")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = dbExec(ctx, tx, `UPDATE tasks SET status=?/*$2*/, updated_at=now(),
		completed_at = CASE WHEN ?/*$2*/='done' THEN COALESCE(completed_at, now()) ELSE NULL END,
		resolution = CASE WHEN ?/*$3*/<>'' THEN ?/*$3*/ ELSE resolution END WHERE id=?/*$1*/`, t.ID, in.Status, strings.TrimSpace(in.Resolution))
	if err != nil {
		return err
	}
	if in.Status == "done" {
		// 1L: atomically mark all direct and nested open subtasks as done when the parent task is completed.
		type openSub struct {
			id     int64
			status string
		}
		var openSubs []openSub
		queue := []int64{t.ID}
		visited := map[int64]bool{t.ID: true}
		for len(queue) > 0 {
			parentID := queue[0]
			queue = queue[1:]
			subRows, err := dbQuery(ctx, tx, `SELECT id, status FROM tasks WHERE parent_id=?/*$1*/`, parentID)
			if err != nil {
				return err
			}
			for subRows.Next() {
				var os openSub
				if err := subRows.Scan(&os.id, &os.status); err == nil && !visited[os.id] {
					visited[os.id] = true
					queue = append(queue, os.id)
					if os.status != "done" && os.status != "rejected" {
						openSubs = append(openSubs, os)
					}
				}
			}
			subRows.Close()
		}
		for _, os := range openSubs {
			if _, err := dbExec(ctx, tx, `UPDATE tasks SET status='done', updated_at=now(), completed_at=COALESCE(completed_at, now()) WHERE id=?/*$1*/`, os.id); err != nil {
				return err
			}
			if _, err := dbExec(ctx, tx, `INSERT INTO task_history(task_id, user_id, field, old_value, new_value) VALUES (?/*$1*/,?/*$2*/,'وضعیت',?/*$3*/,?/*$4*/)`, os.id, u.ID, TaskStatusLabels[os.status], TaskStatusLabels["done"]+" (خودکار با "+t.Key+")"); err != nil {
				return err
			}
		}
	}
	if len(in.Order) > 0 && u.IsManager() && t.ProjectID != nil {
		for i, k := range in.Order {
			dbExec(ctx, tx, `UPDATE tasks SET position=?/*$3*/ WHERE project_id=?/*$1*/ AND key=?/*$2*/`, *t.ProjectID, k, i)
		}
	}
	if in.Status != t.Status {
		if t.Status == "done" && in.Status != "done" {
			dbExec(ctx, tx, `DELETE FROM staff_points WHERE task_id=?/*$1*/`, t.ID)
			dbExec(ctx, tx, `UPDATE tasks SET points_awarded=FALSE WHERE id=?/*$1*/`, t.ID)
		}
		dbExec(ctx, tx, `INSERT INTO task_history(task_id, user_id, field, old_value, new_value) VALUES (?/*$1*/,?/*$2*/,'وضعیت',?/*$3*/,?/*$4*/)`, t.ID, u.ID, TaskStatusLabels[t.Status], TaskStatusLabels[in.Status])
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if in.Status != t.Status {
		msg := fmt.Sprintf("«%s» وضعیت تسک %s (%s) را از «%s» به «%s» تغییر داد", u.FullName, t.Key, truncate(t.Title, 50), TaskStatusLabels[t.Status], TaskStatusLabels[in.Status])
		for _, p := range []*int64{t.CreatorID, t.AssigneeID, t.HolderID} {
			if p != nil && *p != u.ID {
				s.notify(ctx, *p, msg, "/tasks/"+t.Key)
			}
		}
		s.audit(r, u, "task", "تغییر وضعیت تسک", "task", t.Key, TaskStatusLabels[t.Status]+" → "+TaskStatusLabels[in.Status])
	}
	if in.Status == "done" && t.Status != "done" {
		target := u.ID
		if t.AssigneeID != nil {
			target = *t.AssigneeID
		} else if t.HolderID != nil {
			target = *t.HolderID
		}
		if err := s.awardTaskRating(ctx, r, t, target); err != nil {
			logger.Warn("task rating points", "err", err)
		}
		s.learnFromTask(ctx, t.ID) // a solved task becomes agent knowledge
	}
	writeJSON(w, 200, H{"ok": true, "status": in.Status})
	return nil
}

// ---------- referral ----------
func (s *Server) checkReferTarget(ctx context.Context, u *User, orgID, target int64) error {
	var o *int64
	var role string
	if err := dbQueryRow(ctx, s.DB, `SELECT org_id, role FROM users WHERE id=?/*$1*/ AND active`, target).Scan(&o, &role); err != nil || !is(o, orgID) {
		return FieldErr(map[string]string{"to_user": "گیرنده ارجاع عضو فعال این سازمان نیست."})
	}
	switch u.Role {
	case CUS:
		if role != SV {
			return FieldErr(map[string]string{"to_user": "مشتری تسک را فقط به ناظر ارجاع می‌دهد."})
		}
	case SUP:
		if role != SV && role != PM {
			return FieldErr(map[string]string{"to_user": "کارشناس پشتیبانی تسک را به ناظر یا مدیر پروژه ارجاع می‌دهد."})
		}
	default:
		if role == CUS {
			return FieldErr(map[string]string{"to_user": "تسک به مشتری ارجاع نمی‌شود."})
		}
	}
	return nil
}

func (s *Server) referTargets(w http.ResponseWriter, r *http.Request, u *User) error {
	t, err := s.findTask(r.Context(), u, chi.URLParam(r, "key"))
	if err != nil {
		return err
	}
	roles := []string{PM, SV, DEV, SUP, OM}
	switch u.Role {
	case CUS:
		roles = []string{SV}
	case SUP:
		roles = []string{SV, PM}
	}
	people, err := s.list(r.Context(), `SELECT u.id, u.full_name AS name, u.role, u.unit_id, un.name AS unit,
		(SELECT count(*) FROM tasks x WHERE x.assignee_id=u.id AND x.status NOT IN ('done','rejected')) AS open_tasks
		FROM users u LEFT JOIN units un ON un.id=u.unit_id WHERE u.active AND u.org_id=?/*$1*/ AND u.role IN (?/*$2*/) AND u.id<>?/*$3*/ ORDER BY u.role, u.full_name`, t.OrgID, roles, u.ID)
	if err != nil {
		return err
	}
	for _, m := range people {
		m["role_label"] = RoleLabels[fmt.Sprint(m["role"])]
	}
	units := []map[string]any{}
	if u.IsManager() {
		units, _ = s.list(r.Context(), `SELECT id, name, kind FROM units WHERE org_id=?/*$1*/ ORDER BY name`, t.OrgID)
	}
	writeJSON(w, 200, H{"people": people, "units": units})
	return nil
}

func (s *Server) taskRefer(w http.ResponseWriter, r *http.Request, u *User) error {
	t, err := s.findTask(r.Context(), u, chi.URLParam(r, "key"))
	if err != nil {
		return err
	}
	if !taskActions(u, t)["refer"].(bool) {
		return Err(403, "شما اجازه ارجاع این تسک را ندارید.")
	}
	var in struct {
		ToUser int64  `json:"to_user"`
		ToUnit int64  `json:"to_unit"`
		Note   string `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	if in.ToUser == 0 && in.ToUnit == 0 {
		return Bad("گیرنده ارجاع (فرد یا واحد) را انتخاب کنید.")
	}
	if in.ToUnit != 0 && !u.IsManager() {
		return Err(403, "ارجاع به واحد فقط برای ناظر، مدیر پروژه و مدیران است.")
	}
	var toRole string
	if in.ToUser != 0 {
		if err := s.checkReferTarget(ctx, u, t.OrgID, in.ToUser); err != nil {
			return err
		}
		dbQueryRow(ctx, s.DB, `SELECT role FROM users WHERE id=?/*$1*/`, in.ToUser).Scan(&toRole)
	}
	var holder any
	if in.ToUnit != 0 {
		var uo int64
		if dbQueryRow(ctx, s.DB, `SELECT org_id FROM units WHERE id=?/*$1*/`, in.ToUnit).Scan(&uo); uo != t.OrgID {
			return FieldErr(map[string]string{"to_unit": "واحد متعلق به این سازمان نیست."})
		}
		var sv int64
		if dbQueryRow(ctx, s.DB, `SELECT id FROM users WHERE unit_id=?/*$1*/ AND role='supervisor' AND active ORDER BY id LIMIT 1`, in.ToUnit).Scan(&sv) == nil {
			holder = sv
		}
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := dbExec(ctx, tx, `INSERT INTO task_referrals(task_id, from_user, to_user, to_unit, note) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/)`, t.ID, u.ID, nzID(in.ToUser), nzID(in.ToUnit), strings.TrimSpace(in.Note)); err != nil {
		return err
	}
	if in.ToUnit != 0 {
		if _, err := dbExec(ctx, tx, `UPDATE tasks SET current_unit_id=?/*$2*/, updated_at=now() WHERE id=?/*$1*/`, t.ID, in.ToUnit); err != nil {
			return err
		}
		if holder != nil && in.ToUser == 0 {
			if _, err := dbExec(ctx, tx, `UPDATE tasks SET current_holder_id=?/*$2*/ WHERE id=?/*$1*/`, t.ID, holder); err != nil {
				return err
			}
		}
	}
	if in.ToUser != 0 {
		holder = in.ToUser
		if toRole == DEV || toRole == SUP { // referral to a worker = assignment
			if _, err := dbExec(ctx, tx, `UPDATE tasks SET assignee_id=?/*$2*/, current_holder_id=?/*$2*/, status=CASE WHEN status='new' THEN 'todo' ELSE status END, updated_at=now() WHERE id=?/*$1*/`, t.ID, in.ToUser); err != nil {
				return err
			}
		} else {
			if _, err := dbExec(ctx, tx, `UPDATE tasks SET current_holder_id=?/*$2*/, updated_at=now() WHERE id=?/*$1*/`, t.ID, in.ToUser); err != nil {
				return err
			}
		}
		if in.ToUnit == 0 { // show the real unit of the person the task went to
			if _, err := dbExec(ctx, tx, `UPDATE tasks SET current_unit_id=COALESCE((SELECT unit_id FROM users WHERE id=?/*$2*/), current_unit_id) WHERE id=?/*$1*/`, t.ID, in.ToUser); err != nil {
				return err
			}
		}
	}
	if _, err := dbExec(ctx, tx, `INSERT INTO task_history(task_id, user_id, field, new_value) VALUES (?/*$1*/,?/*$2*/,'ارجاع',?/*$3*/)`, t.ID, u.ID, truncate(in.Note, 200)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if h, ok := holder.(int64); ok {
		s.notify(ctx, h, fmt.Sprintf("«%s» تسک %s (%s) را به شما ارجاع داد", u.FullName, t.Key, truncate(t.Title, 50)), "/tasks/"+t.Key)
	}
	s.audit(r, u, "task", "ارجاع تسک", "task", t.Key, in.Note)
	writeJSON(w, 200, H{"ok": true})
	return nil
}

func (s *Server) taskComment(w http.ResponseWriter, r *http.Request, u *User) error {
	t, err := s.findTask(r.Context(), u, chi.URLParam(r, "key"))
	if err != nil {
		return err
	}
	var in struct {
		Body     string `json:"body"`
		Internal bool   `json:"internal"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	if strings.TrimSpace(in.Body) == "" {
		return FieldErr(map[string]string{"body": "متن نظر خالی است."})
	}
	if u.Role == CUS {
		in.Internal = false
	}
	ctx := r.Context()
	if _, err := dbExec(ctx, s.DB, `INSERT INTO task_comments(task_id, author_id, body, internal) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/)`, t.ID, u.ID, in.Body, in.Internal); err != nil {
		return err
	}
	dbExec(ctx, s.DB, `UPDATE tasks SET updated_at=now() WHERE id=?/*$1*/`, t.ID)
	notified := map[int64]bool{u.ID: true}
	for _, word := range strings.Fields(in.Body) {
		if strings.HasPrefix(word, "@") {
			var mid int64
			if dbQueryRow(ctx, s.DB, `SELECT id FROM users WHERE username=?/*$1*/ AND active`, strings.Trim(word[1:], ".,،:;")).Scan(&mid) == nil && !notified[mid] {
				s.notify(ctx, mid, fmt.Sprintf("«%s» در تسک %s (%s) به شما اشاره کرد", u.FullName, t.Key, truncate(t.Title, 50)), "/tasks/"+t.Key)
				notified[mid] = true
			}
		}
	}
	for _, p := range []*int64{t.AssigneeID, t.CreatorID, t.HolderID} {
		if p != nil && !notified[*p] {
			s.notify(ctx, *p, fmt.Sprintf("«%s» نظر جدیدی در تسک %s (%s) ثبت کرد", u.FullName, t.Key, truncate(t.Title, 50)), "/tasks/"+t.Key)
			notified[*p] = true
		}
	}
	writeJSON(w, 201, H{"ok": true})
	return nil
}

func (s *Server) dismissUserMessage(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	ctx := r.Context()
	kind := chi.URLParam(r, "kind")
	switch kind {
	case "notification":
		var exists int64
		err := dbQueryRow(ctx, s.DB, `SELECT id FROM notifications WHERE id=?/*$1*/ AND user_id=?/*$2*/`, id, u.ID).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
	case "mail":
		var exists int64
		err := dbQueryRow(ctx, s.DB, `SELECT id FROM mails WHERE id=?/*$1*/ AND (from_id=?/*$2*/ OR to_id=?/*$2*/)`, id, u.ID).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
	case "task_comment":
		task, err := s.one(ctx, `SELECT t.key FROM task_comments c JOIN tasks t ON t.id=c.task_id WHERE c.id=?/*$1*/`, id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if _, err := s.findTask(ctx, u, fmt.Sprint(task["key"])); err != nil {
			return err
		}
	case "ticket_message":
		var ticketID int64
		err := dbQueryRow(ctx, s.DB, `SELECT ticket_id FROM ticket_messages WHERE id=?/*$1*/`, id).Scan(&ticketID)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if _, err := s.findTicket(ctx, u, ticketID); err != nil {
			return err
		}
	case "followup_note":
		var orgID int64
		var creatorID, assignedID *int64
		err := dbQueryRow(ctx, s.DB, `SELECT f.org_id, f.created_by, f.assigned_to FROM followup_notes n
			JOIN followups f ON f.id=n.followup_id WHERE n.id=?/*$1*/`, id).Scan(&orgID, &creatorID, &assignedID)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if !u.Is(SA) && (orgID != u.OrgID || (!is(creatorID, u.ID) && !is(assignedID, u.ID))) {
			return ErrForbidden
		}
	case "letter":
		var orgID int64
		var fromID, reviewerID *int64
		err := dbQueryRow(ctx, s.DB, `SELECT org_id, from_id, reviewer_id FROM letters WHERE id=?/*$1*/`, id).Scan(&orgID, &fromID, &reviewerID)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if !u.Is(SA) && (orgID != u.OrgID || (!is(fromID, u.ID) && !is(reviewerID, u.ID))) {
			return ErrForbidden
		}
	case "followup":
		var orgID int64
		var creatorID, assignedID *int64
		err := dbQueryRow(ctx, s.DB, `SELECT org_id, created_by, assigned_to FROM followups WHERE id=?/*$1*/`, id).Scan(&orgID, &creatorID, &assignedID)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if !u.Is(SA) && (orgID != u.OrgID || (!is(creatorID, u.ID) && !is(assignedID, u.ID))) {
			return ErrForbidden
		}
	default:
		return ErrNotFound
	}
	if _, err := dbExec(ctx, s.DB, `INSERT IGNORE INTO user_message_dismissals(user_id, kind, message_id) VALUES (?/*$1*/,?/*$2*/,?/*$3*/)`, u.ID, kind, id); err != nil {
		return err
	}
	writeJSON(w, 200, H{"ok": true})
	return nil
}

func (s *Server) taskDelete(w http.ResponseWriter, r *http.Request, u *User) error {
	t, err := s.findTask(r.Context(), u, chi.URLParam(r, "key"))
	if err != nil {
		return err
	}
	// Soft-delete the task (and any descendants for super admin) so it moves to /trash
	// where it can be restored or permanently purged (super admin only).
	ctx := r.Context()
	if u.Is(SA) {
		if _, err := dbExec(ctx, s.DB, `WITH RECURSIVE tree AS (
			SELECT id FROM tasks WHERE id=?/*$1*/
			UNION ALL
			SELECT c.id FROM tasks c JOIN tree ON c.parent_id = tree.id
		) UPDATE tasks SET deleted_at=NOW(), deleted_by=?/*$2*/ WHERE id IN (SELECT id FROM tree)`, t.ID, u.ID); err != nil {
			return err
		}
		s.audit(r, u, "task", "انتقال تسک به سطل زباله", "task", t.Key, t.Title)
		w.WriteHeader(204)
		return nil
	}
	if !taskActions(u, t)["delete"].(bool) {
		return ErrForbidden
	}
	var subs, files, comments int
	dbQueryRow(ctx, s.DB, `SELECT
		(SELECT count(*) FROM tasks WHERE parent_id=?/*$1*/ AND deleted_at IS NULL),
		(SELECT count(*) FROM task_attachments WHERE task_id=?/*$1*/),
		(SELECT count(*) FROM task_comments WHERE task_id=?/*$1*/)`, t.ID).Scan(&subs, &files, &comments)
	if subs > 0 || files > 0 || comments > 0 {
		return FieldErr(map[string]string{"id": "این تسک قابل حذف نیست؛ زیرتسک، فایل پیوست یا گفت‌وگو دارد. آن را ببندید یا از مدیر ارشد برای انتقال به سطل زباله کمک بگیرید."})
	}
	if _, err := dbExec(ctx, s.DB, `UPDATE tasks SET deleted_at=NOW(), deleted_by=?/*$1*/ WHERE id=?/*$2*/`, u.ID, t.ID); err != nil {
		return err
	}
	s.audit(r, u, "task", "انتقال تسک به سطل زباله", "task", t.Key, t.Title)
	w.WriteHeader(204)
	return nil
}

// task categories in use: scoped to the tasks this user is allowed to see
func (s *Server) taskCategories(w http.ResponseWriter, r *http.Request, u *User) error {
	var (
		items []map[string]any
		err   error
	)
	if u.IsManager() {
		items, err = s.list(r.Context(), `SELECT category AS name, count(*) AS n FROM (
			SELECT category FROM tasks WHERE category<>'' AND (org_id=?/*$1*/ OR ?/*$1*/=0)
			UNION ALL SELECT category FROM tickets WHERE category<>'' AND (org_id=?/*$1*/ OR ?/*$1*/=0)) x GROUP BY category ORDER BY n DESC LIMIT 60`, u.OrgID)
	} else {
		wh := &Where{}
		wh.Add("t.category<>''")
		taskScope(wh, u, "t.")
		items, err = s.list(r.Context(), `SELECT t.category AS name, count(*) AS n FROM tasks t WHERE `+wh.SQL()+` GROUP BY t.category ORDER BY n DESC LIMIT 60`, wh.Args...)
	}
	if err != nil {
		return err
	}
	writeJSON(w, 200, items)
	return nil
}

// ---------- kanban board ----------
func (s *Server) projectBoard(w http.ResponseWriter, r *http.Request, u *User) error {
	pid, err := pathID(r, "id")
	if err != nil {
		return err
	}
	proj, err := s.projectVisible(r.Context(), u, pid)
	if err != nil {
		return err
	}
	// Once a colleague can see a project, the board is the shared picture of
	// that project: show every top-level task, not only the cards owned by the
	// viewer. Write/open access is still guarded separately below.
	wh := &Where{}
	wh.Add("t.project_id=?", pid)
	wh.Add("t.parent_id IS NULL")
	if v := q(r, "assignee"); v != "" {
		wh.Add("t.assignee_id=?", v)
	}
	if v := q(r, "priority"); v != "" {
		wh.Add("t.priority=?", v)
	}
	if v := NormalizeFA(q(r, "q")); v != "" {
		wh.Add("t.search_text LIKE ?", "%"+v+"%")
	}
	items, err := s.list(r.Context(), "SELECT "+taskCols+" "+taskJoins+" WHERE "+wh.SQL()+" ORDER BY t.position, t.created_at DESC LIMIT 1000", wh.Args...)
	if err != nil {
		return err
	}
	// Cards outside the viewer's own task scope stay visible but must not turn
	// into links that end in a 404 on the task page.
	openable := map[int64]bool{}
	vwh := &Where{}
	taskScope(vwh, u, "t")
	vwh.Add("t.project_id=?", pid)
	vwh.Add("t.parent_id IS NULL")
	vrows, err := dbQuery(r.Context(), s.DB, "SELECT t.id FROM tasks t WHERE "+vwh.SQL(), vwh.Args...)
	if err != nil {
		return err
	}
	for vrows.Next() {
		var id int64
		if err := vrows.Scan(&id); err != nil {
			vrows.Close()
			return err
		}
		openable[id] = true
	}
	if err := vrows.Err(); err != nil {
		vrows.Close()
		return err
	}
	vrows.Close()
	cols := []H{}
	by := map[string][]map[string]any{}
	for _, m := range items {
		labelTask(m)
		m["can_open"] = openable[toInt64(m["id"])]
		st := fmt.Sprint(m["status"])
		by[st] = append(by[st], m)
	}
	for _, st := range TaskStatuses {
		if st == "rejected" {
			continue
		}
		list := by[st]
		if list == nil {
			list = []map[string]any{}
		}
		cols = append(cols, H{"value": st, "label": TaskStatusLabels[st], "tasks": list})
	}
	members, _ := s.list(r.Context(), `SELECT u.id, u.full_name AS name, u.role FROM users u
		WHERE u.active AND (u.id=?/*$1*/ OR EXISTS (
			SELECT 1 FROM tasks t WHERE t.project_id=?/*$2*/ AND (t.assignee_id=u.id OR t.creator_id=u.id OR t.current_holder_id=u.id)
		)) ORDER BY u.full_name`, nzID(toInt64(proj["manager_id"])), pid)
	writeJSON(w, 200, H{"project": proj, "columns": cols, "members": members, "can_manage": u.IsManager(), "me": u.ID})
	return nil
}
