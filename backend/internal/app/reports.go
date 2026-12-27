package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

// ---------- dashboard (one endpoint, role-shaped payload) ----------
func (s *Server) dashboard(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	wh := &Where{}
	taskScope(wh, u, "t")
	sum, err := s.one(ctx, `SELECT count(*) AS total,
		COUNT(CASE WHEN t.status='done' THEN 1 END) AS done,
		COUNT(CASE WHEN t.status NOT IN ('done','rejected') THEN 1 END) AS open,
		COUNT(CASE WHEN t.status='in_progress' THEN 1 END) AS in_progress,
		COUNT(CASE WHEN t.status='new' THEN 1 END) AS new,
		COUNT(CASE WHEN t.status NOT IN ('done','rejected') AND t.due_date < CURRENT_DATE THEN 1 END) AS overdue,
		round(100.0 * COUNT(CASE WHEN t.status='done' AND t.due_date IS NOT NULL AND DATE(t.completed_at) <= t.due_date THEN 1 END)
			/ NULLIF(COUNT(CASE WHEN t.status='done' AND t.due_date IS NOT NULL THEN 1 END), 0)) AS on_time_pct
		FROM tasks t WHERE `+wh.SQL(), wh.Args...)
	if err != nil {
		return err
	}
	out := H{"role": u.Role, "summary": sum}
	statusRows, _ := s.list(ctx, `SELECT t.status, count(*) AS n FROM tasks t WHERE `+wh.SQL()+` GROUP BY t.status`, wh.Args...)
	for _, m := range statusRows {
		m["label"] = TaskStatusLabels[fmt.Sprint(m["status"])]
	}
	out["status_rows"] = statusRows
	lst := func(extra string, order string, n int, args ...any) []map[string]any {
		w2 := &Where{}
		taskScope(w2, u, "t")
		w2.Add(extra, args...)
		items, _ := s.list(ctx, fmt.Sprintf("SELECT %s %s WHERE %s ORDER BY %s LIMIT %d", taskCols, taskJoins, w2.SQL(), order, n), w2.Args...)
		for _, m := range items {
			labelTask(m)
		}
		return items
	}
	if u.IsManager() {
		out["inbox"] = lst("(t.assignee_id=? OR (t.current_holder_id=? AND t.creator_id<>?)) AND t.status NOT IN ('done','rejected')",
			"FIELD(t.priority,'critical','high','medium','low'), (t.due_date IS NULL), t.due_date", 12, u.ID, u.ID, u.ID)
	} else {
		out["inbox"] = lst("(t.current_holder_id=? OR t.assignee_id=?) AND t.status NOT IN ('done','rejected')",
			"FIELD(t.priority,'critical','high','medium','low'), (t.due_date IS NULL), t.due_date", 12, u.ID, u.ID)
	}
	out["overdue"] = lst("t.status NOT IN ('done','rejected') AND t.due_date < CURRENT_DATE", "t.due_date", 8)
	switch u.Role {
	case SA:
		out["platform"], _ = s.one(ctx, `SELECT (SELECT count(*) FROM organizations WHERE active) AS orgs, (SELECT count(*) FROM users WHERE active) AS users,
			(SELECT count(*) FROM audit_logs WHERE created_at >= CURRENT_DATE) AS logs_today, (SELECT count(*) FROM audit_logs WHERE action='ورود ناموفق' AND created_at > now()-INTERVAL 24 HOUR) AS failed_logins,
			(SELECT count(*) FROM tickets WHERE status<>'closed') AS open_tickets, (SELECT count(*) FROM knowledge WHERE active) AS knowledge,
			(SELECT COALESCE(ROUND(SUM(data_length+index_length)/1024/1024, 2), 0) FROM information_schema.tables WHERE table_schema=DATABASE()) AS db_size`)
		out["orgs"], _ = s.list(ctx, `SELECT o.id, o.name, o.seat_limit, (SELECT count(*) FROM users x WHERE x.org_id=o.id AND x.active AND x.role NOT IN ('customer','super_admin')) AS used,
			(SELECT count(*) FROM tasks t WHERE t.org_id=o.id AND t.status NOT IN ('done','rejected')) AS open_tasks FROM organizations o WHERE o.active ORDER BY o.name`)
		out["recent_logs"], _ = s.list(ctx, `SELECT created_at, username, action, category, detail FROM audit_logs ORDER BY created_at DESC LIMIT 10`)
	case OM:
		out["finance"], _ = s.one(ctx, `SELECT COALESCE(SUM(CASE WHEN status='confirmed' AND paid_on >= DATE_FORMAT(CURRENT_DATE, '%Y-%m-01') THEN amount ELSE 0 END),0) AS month_confirmed,
			COALESCE(SUM(CASE WHEN status='pending' THEN amount ELSE 0 END),0) AS pending, COUNT(CASE WHEN status='pending' THEN 1 END) AS pending_count FROM payments WHERE org_id=?/*$1*/`, u.OrgID)
		out["satisfaction"], _ = s.one(ctx, `SELECT count(*) AS n, COALESCE(round(avg(score),2),0) AS avg FROM satisfaction WHERE org_id=?/*$1*/ AND created_at > now()-INTERVAL 90 DAY`, u.OrgID)
		out["followups"], _ = s.list(ctx, `SELECT f.id, f.title, f.severity, f.status, f.created_at, cb.full_name AS created_by FROM followups f LEFT JOIN users cb ON cb.id=f.created_by
			WHERE f.org_id=?/*$1*/ AND f.status<>'resolved' ORDER BY FIELD(f.severity,'critical','high','normal','info'), f.created_at DESC LIMIT 6`, u.OrgID)
		out["projects"], _ = s.list(ctx, "SELECT "+projectCols+projectJoins+" WHERE p.org_id=?/*$1*/ AND p.status='active' ORDER BY p.created_at DESC LIMIT 8", u.OrgID)
		out["seats"], _ = s.one(ctx, `SELECT seat_limit, (SELECT count(*) FROM users WHERE org_id=?/*$1*/ AND active AND role NOT IN ('customer','super_admin')) AS used FROM organizations WHERE id=?/*$1*/`, u.OrgID)
	case PM:
		out["projects"], _ = s.list(ctx, "SELECT "+projectCols+projectJoins+" WHERE p.manager_id=?/*$1*/ AND p.status IN ('active','on_hold') ORDER BY p.created_at DESC", u.ID)
		out["unassigned"] = lst("t.assignee_id IS NULL AND t.status NOT IN ('done','rejected') AND t.project_id IN (SELECT id FROM projects WHERE manager_id=?)", "t.created_at DESC", 10, u.ID)
		out["review"] = lst("t.status='review' AND t.project_id IN (SELECT id FROM projects WHERE manager_id=?)", "t.updated_at DESC", 10, u.ID)
	case SV:
		out["new_requests"] = lst("t.status='new' AND t.current_holder_id=?", "t.created_at DESC", 12, u.ID)
		out["counts"], _ = s.one(ctx, `SELECT (SELECT count(*) FROM letters WHERE org_id=?/*$1*/ AND status IN ('submitted','under_review')) AS letters,
			(SELECT count(*) FROM code_reviews WHERE org_id=?/*$1*/ AND status='pending') AS reviews,
			(SELECT count(*) FROM tickets WHERE org_id=?/*$1*/ AND status<>'closed' AND created_at < now()-INTERVAL 24 HOUR AND first_response_at IS NULL) AS late_tickets,
			(SELECT count(*) FROM followups WHERE org_id=?/*$1*/ AND created_by=?/*$2*/ AND status<>'resolved') AS my_followups`, u.OrgID, u.ID)
		out["team"], _ = s.list(ctx, `SELECT u.id, u.full_name AS name, u.role,
			COUNT(CASE WHEN t.status NOT IN ('done','rejected') THEN t.id END) AS open,
			COUNT(CASE WHEN t.status NOT IN ('done','rejected') AND t.due_date < CURRENT_DATE THEN t.id END) AS overdue,
			COUNT(CASE WHEN t.status='done' AND t.completed_at > now()-INTERVAL 30 DAY THEN t.id END) AS done_30
			FROM users u LEFT JOIN tasks t ON t.assignee_id=u.id WHERE u.org_id=?/*$1*/ AND u.active AND u.role IN ('developer','support')
			GROUP BY u.id ORDER BY overdue DESC, open DESC LIMIT 20`, u.OrgID)
	case SUP:
		out["tickets"], _ = s.one(ctx, `SELECT COUNT(CASE WHEN status<>'closed' THEN 1 END) AS open, COUNT(CASE WHEN assignee_id IS NULL AND status<>'closed' THEN 1 END) AS unassigned,
			COUNT(CASE WHEN assignee_id=?/*$2*/ AND status<>'closed' THEN 1 END) AS mine, COUNT(CASE WHEN status='waiting_customer' THEN 1 END) AS waiting FROM tickets WHERE org_id=?/*$1*/`, u.OrgID, u.ID)
		out["queue"], _ = s.list(ctx, "SELECT "+ticketCols+ticketJoins+` WHERE k.org_id=?/*$1*/ AND k.status<>'closed' AND (k.assignee_id IS NULL OR k.assignee_id=?/*$2*/)
			ORDER BY FIELD(k.priority,'critical','high','medium','low'), k.created_at LIMIT 12`, u.OrgID, u.ID)
		out["my_score"], _ = s.one(ctx, `SELECT count(*) AS n, COALESCE(round(avg(score),2),0) AS avg FROM satisfaction WHERE staff_id=?/*$1*/`, u.ID)
	case CUS:
		out["my_tickets"], _ = s.list(ctx, "SELECT "+ticketCols+ticketJoins+" WHERE k.customer_id=?/*$1*/ ORDER BY k.updated_at DESC LIMIT 8", u.ID)
		out["my_requests"] = lst("t.creator_id=? AND t.parent_id IS NULL", "t.created_at DESC", 10, u.ID)
		out["projects"], _ = s.list(ctx, "SELECT "+projectCols+projectJoins+" WHERE p.customer_id=?/*$1*/ ORDER BY p.created_at DESC", u.ID)
		out["payments"], _ = s.one(ctx, `SELECT COALESCE(SUM(CASE WHEN status='confirmed' THEN amount ELSE 0 END),0) AS confirmed, COALESCE(SUM(CASE WHEN status='pending' THEN amount ELSE 0 END),0) AS pending FROM payments WHERE customer_id=?/*$1*/`, u.ID)
	case DEV:
		out["reviews"], _ = s.list(ctx, `SELECT id, title, status, created_at, review_note FROM code_reviews WHERE submitter_id=?/*$1*/ ORDER BY created_at DESC LIMIT 5`, u.ID)
		out["subtasks"] = lst("t.parent_id IS NOT NULL AND t.assignee_id=? AND t.status NOT IN ('done','rejected')", "(t.due_date IS NULL), t.due_date", 10, u.ID)
	}
	if !u.Is(CUS) { // the expert sees their own score and rewards on the dashboard
		var total, month, week int64
		dbQueryRow(ctx, s.DB, `SELECT
			COALESCE(sum(p.points),0),
			COALESCE(sum(CASE WHEN p.created_at >= DATE_SUB(NOW(), INTERVAL 30 DAY) THEN p.points ELSE 0 END),0),
			COALESCE(sum(CASE WHEN p.created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY) THEN p.points ELSE 0 END),0)
			FROM staff_points p JOIN tasks t ON t.id=p.task_id
			WHERE p.user_id=?/*$1*/ AND t.status='done' AND (t.due_date IS NULL OR t.completed_at IS NULL OR DATE(t.completed_at) <= t.due_date)`, u.ID).Scan(&total, &month, &week)
		out["my_points"] = H{"total": total, "month": month, "week": week}
		out["my_rewards"], _ = s.list(ctx, `SELECT id, title, amount, note, created_at FROM staff_rewards WHERE user_id=?/*$1*/ ORDER BY created_at DESC LIMIT 5`, u.ID)
	}
	for _, key := range []string{"my_tickets", "queue"} {
		if l, ok := out[key].([]map[string]any); ok {
			for _, m := range l {
				labelTicket(m)
			}
		}
	}
	for _, key := range []string{"projects"} {
		if l, ok := out[key].([]map[string]any); ok {
			for _, m := range l {
				labelProject(m)
			}
		}
	}
	writeJSON(w, 200, out)
	return nil
}

// ---------- reports ----------
func reportRange(r *http.Request) (time.Time, time.Time, H) {
	from := today().AddDate(0, 0, -90)
	to := today().AddDate(0, 0, 1)
	f := H{}
	if v := q(r, "from"); v != "" {
		if t, err := ParseJalali(v); err == nil {
			from = t
			f["از تاریخ"] = v
		}
	}
	if v := q(r, "to"); v != "" {
		if t, err := ParseJalali(v); err == nil {
			to = t.AddDate(0, 0, 1)
			f["تا تاریخ"] = v
		}
	}
	return from, to, f
}

func (s *Server) reportScopeOrg(r *http.Request, u *User) int64 {
	if u.Is(SA) {
		return int64(qInt(r, "org", 0))
	}
	return u.OrgID
}

func (s *Server) reports(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	kind := q(r, "type")
	from, to, filters := reportRange(r)
	org := s.reportScopeOrg(r, u)
	pmOnly := u.Is(PM) // a project manager reports on their own projects
	projCond := "TRUE"
	if pmOnly {
		projCond = fmt.Sprintf("t.project_id IN (SELECT id FROM projects WHERE manager_id=%d)", u.ID)
	}
	available := []H{{"value": "staff", "label": "عملکرد کارکنان"}, {"value": "projects", "label": "پیشرفت پروژه‌ها"}, {"value": "tickets", "label": "پشتیبانی و تیکت‌ها"},
		{"value": "trend", "label": "روند ماهانه"}}
	if u.Is(SA, OM) {
		available = append(available, H{"value": "trend_year", "label": "روند سالانه"}, H{"value": "finance", "label": "مالی و واریزی‌ها"}, H{"value": "satisfaction", "label": "رضایت‌مندی"})
	}
	if kind == "" {
		kind = "staff"
	}
	if kind == "trend_year" && q(r, "from") == "" { // the yearly view needs a wider default window
		from = today().AddDate(-4, 0, 0)
	}
	out := H{"type": kind, "reports": available}
	switch kind {
	case "staff":
		rows, err := s.list(ctx, fmt.Sprintf(`SELECT u.id, u.full_name AS name, u.role, un.name AS unit,
			count(t.id) AS total,
			COUNT(CASE WHEN t.status='done' THEN t.id END) AS done,
			COUNT(CASE WHEN t.status NOT IN ('done','rejected') THEN t.id END) AS open,
			COUNT(CASE WHEN t.status NOT IN ('done','rejected') AND t.due_date < CURRENT_DATE THEN t.id END) AS overdue,
			round(100.0*COUNT(CASE WHEN t.status='done' AND t.due_date IS NOT NULL AND DATE(t.completed_at)<=t.due_date THEN t.id END)/NULLIF(COUNT(CASE WHEN t.status='done' AND t.due_date IS NOT NULL THEN t.id END),0)) AS on_time_pct,
			COALESCE(sum(t.spent_hours),0) AS hours,
			(SELECT count(*) FROM tickets k WHERE k.assignee_id=u.id AND k.created_at >= ?/*$2*/ AND k.created_at < ?/*$3*/) AS tickets,
			(SELECT round(avg(score),2) FROM satisfaction x WHERE x.staff_id=u.id AND x.created_at >= ?/*$2*/ AND x.created_at < ?/*$3*/) AS satisfaction,
			(SELECT count(*) FROM code_reviews c WHERE c.submitter_id=u.id AND c.status='approved') AS approved_reviews
			FROM users u LEFT JOIN units un ON un.id=u.unit_id
			LEFT JOIN tasks t ON t.assignee_id=u.id AND t.created_at >= ?/*$2*/ AND t.created_at < ?/*$3*/ AND %s
			WHERE u.active AND u.role IN ('developer','support','supervisor','project_manager') AND (?/*$1*/=0 OR u.org_id=?/*$1*/)
			GROUP BY u.id, un.name ORDER BY done DESC, overdue`, projCond), org, from, to)
		if err != nil {
			return err
		}
		for _, m := range rows {
			m["role_label"] = RoleLabels[fmt.Sprint(m["role"])]
		}
		if wantsExcel(r) {
			data := [][]any{}
			var tt, td, to2, tov int64
			for _, m := range rows {
				tt += toInt64(m["total"])
				td += toInt64(m["done"])
				to2 += toInt64(m["open"])
				tov += toInt64(m["overdue"])
				data = append(data, []any{m["name"], m["role_label"], m["unit"], m["total"], m["done"], m["open"], m["overdue"], m["on_time_pct"], m["hours"], m["tickets"], m["satisfaction"], m["approved_reviews"]})
			}
			return s.excel(w, r, u, "گزارش عملکرد کارکنان", []Col{{"نام", 22}, {"نقش", 20}, {"واحد", 16}, {"کل تسک", 9}, {"انجام‌شده", 9}, {"باز", 7}, {"معوق", 7}, {"به‌موقع ٪", 9}, {"ساعت کار", 9}, {"تیکت", 7}, {"رضایت", 7}, {"سورس تأییدشده", 12}},
				data, filters, []any{"جمع", "", "", tt, td, to2, tov, "", "", "", "", ""}, "Staff_Report")
		}
		out["rows"] = rows
	case "projects":
		cond := "(?/*$1*/=0 OR p.org_id=?/*$1*/)"
		if pmOnly {
			cond += fmt.Sprintf(" AND p.manager_id=%d", u.ID)
		}
		rows, err := s.list(ctx, "SELECT "+projectCols+projectJoins+" WHERE "+cond+" ORDER BY p.status, p.name", org)
		if err != nil {
			return err
		}
		for _, m := range rows {
			labelProject(m)
		}
		if wantsExcel(r) {
			data := [][]any{}
			for _, m := range rows {
				data = append(data, []any{m["key"], m["name"], m["manager"], m["customer"], m["status_label"], m["total"], m["done"], m["overdue"], m["progress"], m["budget"], m["paid"], m["end_date"]})
			}
			return s.excel(w, r, u, "گزارش پیشرفت پروژه‌ها", []Col{{"کلید", 9}, {"پروژه", 26}, {"مدیر پروژه", 16}, {"مشتری", 16}, {"وضعیت", 10}, {"کل", 7}, {"انجام", 7}, {"معوق", 7}, {"پیشرفت ٪", 9}, {"بودجه", 15}, {"دریافتی", 15}, {"پایان", 11}}, data, filters, nil, "Projects_Report")
		}
		out["rows"] = rows
	case "tickets":
		rows, err := s.list(ctx, `SELECT COALESCE(NULLIF(k.category,''),'بدون دسته') AS category, count(*) AS total,
			COUNT(CASE WHEN k.status='closed' THEN 1 END) AS closed, COUNT(CASE WHEN k.status<>'closed' THEN 1 END) AS open,
			round(avg(TIMESTAMPDIFF(SECOND, k.created_at, k.first_response_at)/3600), 1) AS first_response_h,
			round(avg(TIMESTAMPDIFF(SECOND, k.created_at, k.closed_at)/3600), 1) AS resolve_h,
			round(avg(x.score),2) AS satisfaction
			FROM tickets k LEFT JOIN satisfaction x ON x.target_type='ticket' AND x.target_id=k.id
			WHERE (?/*$1*/=0 OR k.org_id=?/*$1*/) AND k.created_at >= ?/*$2*/ AND k.created_at < ?/*$3*/ GROUP BY 1 ORDER BY total DESC`, org, from, to)
		if err != nil {
			return err
		}
		if wantsExcel(r) {
			data := [][]any{}
			for _, m := range rows {
				data = append(data, []any{m["category"], m["total"], m["closed"], m["open"], m["first_response_h"], m["resolve_h"], m["satisfaction"]})
			}
			return s.excel(w, r, u, "گزارش پشتیبانی و تیکت‌ها", []Col{{"دسته", 22}, {"کل", 8}, {"بسته", 8}, {"باز", 8}, {"اولین پاسخ (ساعت)", 16}, {"زمان حل (ساعت)", 15}, {"رضایت", 8}}, data, filters, nil, "Tickets_Report")
		}
		out["rows"] = rows
	case "trend", "finance", "satisfaction":
		if (kind == "finance" || kind == "satisfaction") && !u.Is(SA, OM) {
			return ErrForbidden
		}
		return s.monthly(w, r, u, kind, org, from, to, filters, out, projCond)
	case "trend_year":
		if !u.Is(SA, OM) {
			return ErrForbidden
		}
		return s.yearly(w, r, u, org, from, to, filters, out, projCond)
	default:
		return Bad("نوع گزارش نامعتبر است.")
	}
	writeJSON(w, 200, out)
	return nil
}

// monthly buckets by Jalali month (computed in Go so the database stays calendar-agnostic).
func (s *Server) monthly(w http.ResponseWriter, r *http.Request, u *User, kind string, org int64, from, to time.Time, filters H, out H, projCond string) error {
	ctx := r.Context()
	type bucket struct {
		key, label string
		a, b, c    float64
		n          int
	}
	b := map[string]*bucket{}
	get := func(t time.Time) *bucket {
		k, l := JMonthKey(t)
		if b[k] == nil {
			b[k] = &bucket{key: k, label: l}
		}
		return b[k]
	}
	var cols []Col
	var title string
	switch kind {
	case "trend":
		title = "روند ماهانه تسک‌ها"
		cols = []Col{{"ماه", 16}, {"ایجادشده", 12}, {"انجام‌شده", 12}, {"تیکت", 10}}
		addRows(ctx, s, fmt.Sprintf(`SELECT t.created_at FROM tasks t WHERE (?/*$1*/=0 OR t.org_id=?/*$1*/) AND t.created_at >= ?/*$2*/ AND t.created_at < ?/*$3*/ AND %s`, projCond), func(t time.Time, _ float64) { get(t).a++ }, org, from, to)
		addRows(ctx, s, fmt.Sprintf(`SELECT t.completed_at FROM tasks t WHERE (?/*$1*/=0 OR t.org_id=?/*$1*/) AND t.completed_at >= ?/*$2*/ AND t.completed_at < ?/*$3*/ AND %s`, projCond), func(t time.Time, _ float64) { get(t).b++ }, org, from, to)
		addRows(ctx, s, `SELECT created_at FROM tickets WHERE (?/*$1*/=0 OR org_id=?/*$1*/) AND created_at >= ?/*$2*/ AND created_at < ?/*$3*/`, func(t time.Time, _ float64) { get(t).c++ }, org, from, to)
	case "finance":
		title = "گزارش ماهانه واریزی‌ها"
		cols = []Col{{"ماه", 16}, {"تأییدشده (ریال)", 18}, {"در انتظار (ریال)", 18}, {"رد شده (ریال)", 16}, {"تعداد", 8}}
		rows, err := dbQuery(ctx, s.DB, `SELECT paid_on, amount, status FROM payments WHERE (?/*$1*/=0 OR org_id=?/*$1*/) AND paid_on >= ?/*$2*/ AND paid_on < ?/*$3*/`, org, from, to)
		if err != nil {
			return err
		}
		for rows.Next() {
			var t time.Time
			var amt float64
			var st string
			rows.Scan(&t, &amt, &st)
			bk := get(t)
			bk.n++
			switch st {
			case "confirmed":
				bk.a += amt
			case "pending":
				bk.b += amt
			default:
				bk.c += amt
			}
		}
		rows.Close()
		out["by_customer"], _ = s.list(ctx, `SELECT c.full_name AS customer, c.company, COALESCE(SUM(CASE WHEN x.status='confirmed' THEN x.amount ELSE 0 END),0) AS confirmed,
			COALESCE(SUM(CASE WHEN x.status='pending' THEN x.amount ELSE 0 END),0) AS pending FROM payments x JOIN users c ON c.id=x.customer_id
			WHERE (?/*$1*/=0 OR x.org_id=?/*$1*/) AND x.paid_on >= ?/*$2*/ AND x.paid_on < ?/*$3*/ GROUP BY c.id ORDER BY confirmed DESC LIMIT 20`, org, from, to)
	case "satisfaction":
		title = "گزارش ماهانه رضایت‌مندی"
		cols = []Col{{"ماه", 16}, {"میانگین امتیاز", 14}, {"تعداد نظر", 10}, {"راضی (۴-۵)", 11}, {"ناراضی (۱-۲)", 11}}
		rows, err := dbQuery(ctx, s.DB, `SELECT created_at, score FROM satisfaction WHERE (?/*$1*/=0 OR org_id=?/*$1*/) AND created_at >= ?/*$2*/ AND created_at < ?/*$3*/`, org, from, to)
		if err != nil {
			return err
		}
		for rows.Next() {
			var t time.Time
			var sc float64
			rows.Scan(&t, &sc)
			bk := get(t)
			bk.n++
			bk.a += sc
			if sc >= 4 {
				bk.b++
			} else if sc <= 2 {
				bk.c++
			}
		}
		rows.Close()
		out["by_staff"], _ = s.list(ctx, `SELECT st.full_name AS staff, st.role, count(*) AS n, round(avg(x.score),2) AS avg FROM satisfaction x JOIN users st ON st.id=x.staff_id
			WHERE (?/*$1*/=0 OR x.org_id=?/*$1*/) AND x.created_at >= ?/*$2*/ AND x.created_at < ?/*$3*/ GROUP BY st.id ORDER BY avg DESC`, org, from, to)
	}
	keys := make([]string, 0, len(b))
	for k := range b {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	rows := []H{}
	data := [][]any{}
	for _, k := range keys {
		bk := b[k]
		switch kind {
		case "trend":
			rows = append(rows, H{"month": bk.label, "created": bk.a, "done": bk.b, "tickets": bk.c})
			data = append(data, []any{bk.label, int64(bk.a), int64(bk.b), int64(bk.c)})
		case "finance":
			rows = append(rows, H{"month": bk.label, "confirmed": bk.a, "pending": bk.b, "rejected": bk.c, "count": bk.n})
			data = append(data, []any{bk.label, int64(bk.a), int64(bk.b), int64(bk.c), bk.n})
		case "satisfaction":
			avg := 0.0
			if bk.n > 0 {
				avg = float64(int(bk.a/float64(bk.n)*100)) / 100
			}
			rows = append(rows, H{"month": bk.label, "avg": avg, "count": bk.n, "happy": bk.b, "unhappy": bk.c})
			data = append(data, []any{bk.label, avg, bk.n, int64(bk.b), int64(bk.c)})
		}
	}
	if wantsExcel(r) {
		return s.excel(w, r, u, title, cols, data, filters, nil, strings.Title(kind)+"_Report")
	}
	out["rows"] = rows
	writeJSON(w, 200, out)
	return nil
}

// yearly buckets by Jalali year: the annual view next to the monthly trend.
func (s *Server) yearly(w http.ResponseWriter, r *http.Request, u *User, org int64, from, to time.Time, filters H, out H, projCond string) error {
	ctx := r.Context()
	type bucket struct {
		key, label             string
		created, done, tickets int
	}
	b := map[string]*bucket{}
	get := func(t time.Time) *bucket {
		jy, _, _ := ToJalali(t)
		k := fmt.Sprint(jy)
		if b[k] == nil {
			b[k] = &bucket{key: k, label: "سال " + fmt.Sprint(jy)}
		}
		return b[k]
	}
	addRows(ctx, s, fmt.Sprintf(`SELECT t.created_at FROM tasks t WHERE (?/*$1*/=0 OR t.org_id=?/*$1*/) AND t.created_at >= ?/*$2*/ AND t.created_at < ?/*$3*/ AND %s`, projCond), func(t time.Time, _ float64) { get(t).created++ }, org, from, to)
	addRows(ctx, s, fmt.Sprintf(`SELECT t.completed_at FROM tasks t WHERE (?/*$1*/=0 OR t.org_id=?/*$1*/) AND t.completed_at >= ?/*$2*/ AND t.completed_at < ?/*$3*/ AND %s`, projCond), func(t time.Time, _ float64) { get(t).done++ }, org, from, to)
	addRows(ctx, s, `SELECT created_at FROM tickets WHERE (?/*$1*/=0 OR org_id=?/*$1*/) AND created_at >= ?/*$2*/ AND created_at < ?/*$3*/`, func(t time.Time, _ float64) { get(t).tickets++ }, org, from, to)
	keys := make([]string, 0, len(b))
	for k := range b {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	rows := []H{}
	data := [][]any{}
	for _, k := range keys {
		bk := b[k]
		rows = append(rows, H{"year": bk.label, "created": bk.created, "done": bk.done, "tickets": bk.tickets})
		data = append(data, []any{bk.label, bk.created, bk.done, bk.tickets})
	}
	if wantsExcel(r) {
		return s.excel(w, r, u, "روند سالانه", []Col{{"سال", 14}, {"ایجادشده", 12}, {"انجام‌شده", 12}, {"تیکت", 10}}, data, filters, nil, "Yearly_Trend")
	}
	out["rows"] = rows
	writeJSON(w, 200, out)
	return nil
}

func addRows(ctx context.Context, s *Server, sql string, fn func(time.Time, float64), args ...any) {
	rows, err := dbQuery(ctx, s.DB, sql, args...)
	if err != nil {
		logger.Error("report query", "err", err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var t time.Time
		if rows.Scan(&t) == nil {
			fn(t, 0)
		}
	}
}

func parseFlexibleDate(v string) (time.Time, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return time.Time{}, false
	}
	if t, err := ParseJalali(v); err == nil {
		return t, true
	}
	norm := strings.ReplaceAll(v, "-", "/")
	if t, err := ParseJalali(norm); err == nil {
		return t, true
	}
	for _, layout := range []string{"2006-01-02", "2006/01/02"} {
		if t, err := time.ParseInLocation(layout, v, time.Local); err == nil {
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local), true
		}
	}
	return time.Time{}, false
}

// ---------- audit log, grouped by period ----------
func (s *Server) auditLog(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	t0 := today()
	weekStart := t0.AddDate(0, 0, -((int(t0.Weekday()) + 1) % 7)) // Iranian week starts Saturday
	jy, jm, _ := ToJalali(t0)
	monthStart := FromJalali(jy, jm, 1)
	periods := []struct {
		key, label string
		from, to   time.Time
	}{
		{"today", "امروز", t0, t0.AddDate(0, 0, 1)},
		{"yesterday", "دیروز", t0.AddDate(0, 0, -1), t0},
		{"this_week", "این هفته", weekStart, t0.AddDate(0, 0, 1)},
		{"last_week", "هفته گذشته", weekStart.AddDate(0, 0, -7), weekStart},
		{"this_month", "این ماه", monthStart, t0.AddDate(0, 0, 1)},
		{"last_30", "۳۰ روز اخیر", t0.AddDate(0, 0, -29), t0.AddDate(0, 0, 1)},
	}
	wh := &Where{}
	if !u.Is(SA) {
		wh.Add("a.org_id=?", u.OrgID)
	}
	applied := H{}
	period := q(r, "period")
	if period == "" || period == "live" {
		period = "live"
		applied["حالت"] = "زنده · ۱۰ رویداد آخر"
	} else {
		for _, p := range periods {
			if p.key == period {
				wh.Add("a.created_at>=?", p.from)
				wh.Add("a.created_at<?", p.to)
				applied["بازه"] = fmt.Sprintf("%s (%s تا %s)", p.label, JDate(p.from), JDate(p.to.AddDate(0, 0, -1)))
			}
		}
	}
	if period == "custom" {
		if v := q(r, "from"); v != "" {
			if t, ok := parseFlexibleDate(v); ok {
				wh.Add("a.created_at>=?", t)
				applied["از تاریخ"] = v
			}
		}
		if v := q(r, "to"); v != "" {
			if t, ok := parseFlexibleDate(v); ok {
				wh.Add("a.created_at<?", t.AddDate(0, 0, 1))
				applied["تا تاریخ"] = v
			}
		}
		if v := q(r, "from_time"); v != "" {
			if _, err := time.Parse("15:04", v); err == nil {
				wh.Add("TIME(a.created_at)>=?", v)
				applied["از ساعت"] = v
			}
		}
		if v := q(r, "to_time"); v != "" {
			if _, err := time.Parse("15:04", v); err == nil {
				wh.Add("TIME(a.created_at)<=?", v)
				applied["تا ساعت"] = v
			}
		}
	}
	// one specific day: the manager clicks a day and only that day is loaded
	if v := q(r, "day"); v != "" {
		if t, ok := parseFlexibleDate(v); ok {
			wh.Add("a.created_at>=?", t)
			wh.Add("a.created_at<?", t.AddDate(0, 0, 1))
			applied["روز"] = JDate(t)
		}
	}
	if v := q(r, "category"); v != "" {
		wh.Add("a.category=?", v)
		applied["دسته"] = AuditCategories[v]
	}
	if v := q(r, "role"); v != "" {
		wh.Add("a.role=?", v)
	}
	if v := q(r, "user"); v != "" {
		wh.Add("a.username=?", strings.ToLower(v))
	}
	if v := strings.ToLower(strings.TrimSpace(q(r, "q"))); v != "" {
		wh.Add("CONCAT(a.username, ' ', a.action, ' ', a.detail, ' ', a.entity_id) LIKE ?", "%"+v+"%")
		applied["جستجو"] = v
	}
	if q(r, "failed") == "1" {
		wh.Add("a.action='ورود ناموفق'")
	}
	sel := `a.id, a.created_at, a.username, a.role, a.action, a.category, a.entity, a.entity_id, a.detail, a.ip, a.method, a.path`
	base := `FROM audit_logs a WHERE ` + wh.SQL()
	if wantsExcel(r) {
		items, err := s.list(ctx, "SELECT "+sel+" "+base+" ORDER BY a.created_at DESC LIMIT 100000", wh.Args...)
		if err != nil {
			return err
		}
		rows := [][]any{}
		for _, m := range items {
			rows = append(rows, []any{m["created_at"], m["username"], RoleLabels[fmt.Sprint(m["role"])], AuditCategories[fmt.Sprint(m["category"])], m["action"], m["entity_id"], m["detail"], m["ip"], m["method"], m["path"]})
		}
		return s.excel(w, r, u, "لاگ ممیزی سامانه", []Col{{"زمان", 17}, {"کاربر", 14}, {"نقش", 18}, {"دسته", 14}, {"عملیات", 22}, {"شناسه", 14}, {"جزئیات", 34}, {"IP", 15}, {"متد", 7}, {"مسیر", 28}}, rows, applied, nil, "AuditLog")
	}
	pageSize := 50
	if period == "live" {
		pageSize = 10
	}
	res, err := s.page(r, sel, base, "a.created_at DESC", wh.Args, pageSize)
	if err != nil {
		return err
	}
	if period == "live" {
		res["page_size"] = 10
		res["pages"] = 1
	}
	for _, m := range res["results"].([]map[string]any) {
		m["role_label"] = RoleLabels[fmt.Sprint(m["role"])]
		m["category_label"] = AuditCategories[fmt.Sprint(m["category"])]
	}
	// counts per period (cheap: indexed on created_at)
	orgCond, orgArgs := "TRUE", []any{}
	if !u.Is(SA) {
		orgCond, orgArgs = "org_id=?/*$3*/", []any{u.OrgID}
	}
	groups := []H{}
	for _, p := range periods {
		var n int64
		dbQueryRow(ctx, s.DB, `SELECT count(*) FROM audit_logs WHERE created_at >= ?/*$1*/ AND created_at < ?/*$2*/ AND `+orgCond, append([]any{p.from, p.to}, orgArgs...)...).Scan(&n)
		groups = append(groups, H{"key": p.key, "label": p.label, "from": JDate(p.from), "to": JDate(p.to.AddDate(0, 0, -1)), "count": n})
	}
	cats, _ := s.list(ctx, `SELECT category, count(*) AS n FROM audit_logs a WHERE `+wh.SQL()+` GROUP BY category ORDER BY n DESC`, wh.Args...)
	for _, c := range cats {
		c["label"] = AuditCategories[fmt.Sprint(c["category"])]
	}
	// last 30 days, one row per day, so a huge log is browsed day by day instead of all at once
	dwh := &Where{}
	if !u.Is(SA) {
		dwh.Add("org_id=?", u.OrgID)
	}
	dwh.Add("created_at >= DATE_SUB(CURRENT_DATE, INTERVAL 29 DAY)")
	days, _ := s.list(ctx, `SELECT DATE(created_at) AS day, count(*) AS n FROM audit_logs WHERE `+dwh.SQL()+` GROUP BY 1 ORDER BY 1 DESC`, dwh.Args...)
	res["periods"] = groups
	res["categories"] = cats
	res["days"] = days
	res["applied"] = applied
	writeJSON(w, 200, res)
	return nil
}

// ---------- notifications ----------
func (s *Server) notifications(w http.ResponseWriter, r *http.Request, u *User) error {
	sa := 0
	if u.Is(SA) {
		sa = 1
	}
	liveCond := `AND (n.link NOT LIKE '/tasks/%' OR EXISTS (SELECT 1 FROM tasks t WHERE CONCAT('/tasks/', t.key) = n.link AND t.deleted_at IS NULL))` +
		` AND (n.link NOT LIKE '/letters/%' OR EXISTS (SELECT 1 FROM letters l WHERE CONCAT('/letters/', l.id) = n.link AND (l.from_id=?/*$1*/ OR l.reviewer_id=?/*$1*/ OR ?/*$2*/=1)))`
	res, err := s.page(r, "n.id, n.text, n.link, n.read_at, n.created_at",
		"FROM notifications n WHERE n.user_id=?/*$1*/ AND NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=?/*$1*/ AND d.kind='notification' AND d.message_id=n.id) "+liveCond,
		"n.created_at DESC", []any{u.ID, sa}, 30)
	if err != nil {
		return err
	}
	if rows, ok := res["results"].([]map[string]any); ok && u.IsManager() {
		cache := map[string]string{}
		for _, m := range rows {
			txt := fmt.Sprint(m["text"])
			link := fmt.Sprint(m["link"])
			if strings.HasPrefix(link, "/tasks/") && !strings.HasPrefix(txt, "«") && !strings.Contains(txt, "به شما ارجاع شد:") {
				key := strings.TrimPrefix(link, "/tasks/")
				extra, seen := cache[key]
				if !seen {
					var title, who string
					if dbQueryRow(r.Context(), s.DB, `SELECT t.title, COALESCE(a.full_name, h.full_name, '') FROM tasks t LEFT JOIN users a ON a.id=t.assignee_id LEFT JOIN users h ON h.id=t.current_holder_id WHERE t.key=?/*$1*/`, key).Scan(&title, &who) == nil && title != "" {
						extra = " — " + truncate(title, 50)
						if who != "" {
							extra += " (" + who + ")"
						}
					}
					cache[key] = extra
				}
				if extra != "" {
					m["text"] = txt + extra
				}
			}
		}
	}
	var unread int
	dbQueryRow(r.Context(), s.DB, `SELECT count(*) FROM notifications n WHERE n.user_id=?/*$1*/ AND n.read_at IS NULL
		AND NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=?/*$1*/ AND d.kind='notification' AND d.message_id=n.id) `+liveCond, u.ID, sa).Scan(&unread)
	res["unread"] = unread
	writeJSON(w, 200, res)
	return nil
}

func (s *Server) counters(w http.ResponseWriter, r *http.Request, u *User) error {
	sa := 0
	if u.Is(SA) {
		sa = 1
	}
	inboxCond := `deleted_at IS NULL AND (current_holder_id=?/*$1*/ OR assignee_id=?/*$1*/) AND status NOT IN ('done','rejected')`
	if u.IsManager() {
		inboxCond = `deleted_at IS NULL AND (assignee_id=?/*$1*/ OR (current_holder_id=?/*$1*/ AND creator_id<>?/*$1*/)) AND status NOT IN ('done','rejected')`
	}
	letterPerm := `AND (n.link NOT LIKE '/letters/%' OR EXISTS (SELECT 1 FROM letters l WHERE CONCAT('/letters/', l.id) = n.link AND (l.from_id=?/*$1*/ OR l.reviewer_id=?/*$1*/ OR ?/*$2*/=1)))`
	c, err := s.one(r.Context(), `SELECT (SELECT count(*) FROM notifications n WHERE n.user_id=?/*$1*/ AND n.read_at IS NULL
			AND NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=?/*$1*/ AND d.kind='notification' AND d.message_id=n.id)
			AND (n.link NOT LIKE '/tasks/%' OR EXISTS (SELECT 1 FROM tasks t WHERE CONCAT('/tasks/', t.key) = n.link AND t.deleted_at IS NULL)) `+letterPerm+`) AS notifications,
		(SELECT count(*) FROM mails m WHERE m.to_id=?/*$1*/ AND m.read_at IS NULL AND NOT m.archived_by_recipient
			AND NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=?/*$1*/ AND d.kind='mail' AND d.message_id=m.id)) AS mail,
		(SELECT count(*) FROM notifications n WHERE n.user_id=?/*$1*/ AND n.read_at IS NULL AND n.link LIKE '/letters%'
			AND NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=?/*$1*/ AND d.kind='notification' AND d.message_id=n.id) `+letterPerm+`) AS letters,
		(SELECT count(*) FROM notifications n WHERE n.user_id=?/*$1*/ AND n.read_at IS NULL AND n.link LIKE '/followups%'
			AND NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=?/*$1*/ AND d.kind='notification' AND d.message_id=n.id)) AS followups,
		(SELECT count(*) FROM tasks WHERE `+inboxCond+`) AS inbox`, u.ID, sa)
	if err != nil {
		return err
	}
	var chatUnread int64
	if s.ensureChatTables(r.Context()) == nil {
		_ = dbQueryRow(r.Context(), s.DB, `SELECT
			(SELECT count(*) FROM chat_messages m WHERE m.group_id IS NULL AND m.recipient_id=?/*$1*/ AND m.id > COALESCE((SELECT cr.last_read_id FROM chat_reads cr WHERE cr.user_id=?/*$1*/ AND cr.peer_id=m.sender_id AND cr.group_id=0), 0)) +
			(SELECT count(*) FROM chat_messages m JOIN chat_group_members gm ON gm.group_id=m.group_id AND gm.user_id=?/*$1*/ WHERE m.group_id IS NOT NULL AND m.sender_id<>?/*$1*/ AND m.id > COALESCE((SELECT cr.last_read_id FROM chat_reads cr WHERE cr.user_id=?/*$1*/ AND cr.peer_id=0 AND cr.group_id=m.group_id), 0))`, u.ID).Scan(&chatUnread)
	}
	c["chat"] = chatUnread
	writeJSON(w, 200, c)
	return nil
}

func (s *Server) notificationsRead(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	if id := strings.TrimSpace(q(r, "id")); id != "" {
		var exists int64
		err := dbQueryRow(ctx, s.DB, `SELECT id FROM notifications WHERE user_id=?/*$1*/ AND id=?/*$2*/`, u.ID, id).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if _, err := dbExec(ctx, s.DB, `UPDATE notifications SET read_at=now() WHERE user_id=?/*$1*/ AND id=?/*$2*/ AND read_at IS NULL`, u.ID, id); err != nil {
			return err
		}
	} else {
		if _, err := dbExec(ctx, s.DB, `UPDATE notifications SET read_at=now() WHERE user_id=?/*$1*/ AND read_at IS NULL`, u.ID); err != nil {
			return err
		}
	}
	writeJSON(w, 200, H{"ok": true})
	return nil
}

// ---------- API explorer ----------
func (s *Server) apiRoutes(w http.ResponseWriter, r *http.Request, u *User) error {
	out := make([]H, 0, len(s.Routes))
	for _, rt := range s.Routes {
		roles := []string{}
		for _, x := range rt.Roles {
			roles = append(roles, RoleLabels[x])
		}
		out = append(out, H{"method": rt.Method, "path": rt.Path, "group": rt.Group, "title": rt.Title, "roles": roles,
			"sample": rt.Sample, "public": rt.Public, "exports": rt.Exports})
	}
	var dbOK bool
	start := time.Now()
	dbOK = s.DB.PingContext(r.Context()) == nil
	st := s.DB.Stats()
	llm := s.llm()
	writeJSON(w, 200, H{"routes": out, "health": H{"db": dbOK, "db_ping_ms": time.Since(start).Milliseconds(), "pool_total": st.OpenConnections,
		"pool_idle": st.Idle, "pool_max": st.MaxOpenConnections, "llm": llm.Key != "", "llm_model": llm.Model, "server_time": JDateTime(time.Now())}})
	return nil
}
