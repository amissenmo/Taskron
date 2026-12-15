package app

import (
	"fmt"
	"net/http"
	"strings"
)

// ---------- satisfaction (رضایت‌مندی) ----------
func (s *Server) satisfactionCreate(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		TargetType string `json:"target_type"`
		TargetID   int64  `json:"target_id"`
		Score      int    `json:"score"`
		Comment    string `json:"comment"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	if in.Score < 1 || in.Score > 5 {
		return FieldErr(map[string]string{"score": "امتیاز بین ۱ تا ۵ است."})
	}
	ctx := r.Context()
	var staff *int64
	var org int64
	switch in.TargetType {
	case "ticket":
		if err := dbQueryRow(ctx, s.DB, `SELECT org_id, assignee_id FROM tickets WHERE id=?/*$1*/ AND customer_id=?/*$2*/`, in.TargetID, u.ID).Scan(&org, &staff); err != nil {
			return ErrNotFound
		}
	case "task":
		if err := dbQueryRow(ctx, s.DB, `SELECT org_id, assignee_id FROM tasks WHERE id=?/*$1*/ AND creator_id=?/*$2*/ AND status='done'`, in.TargetID, u.ID).Scan(&org, &staff); err != nil {
			return Bad("فقط برای تسک انجام‌شده‌ای که خودتان ثبت کرده‌اید می‌توانید رضایت ثبت کنید.")
		}
	case "project":
		if err := dbQueryRow(ctx, s.DB, `SELECT org_id, manager_id FROM projects WHERE id=?/*$1*/ AND customer_id=?/*$2*/`, in.TargetID, u.ID).Scan(&org, &staff); err != nil {
			return ErrNotFound
		}
	default:
		return Bad("موضوع نظرسنجی معتبر نیست.")
	}
	_, err := dbExec(ctx, s.DB, `INSERT INTO satisfaction(org_id, customer_id, target_type, target_id, staff_id, score, comment) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/)
		ON DUPLICATE KEY UPDATE score=VALUES(score), comment=VALUES(comment), created_at=now()`,
		org, u.ID, in.TargetType, in.TargetID, staff, in.Score, in.Comment)
	if err != nil {
		return err
	}
	if staff != nil {
		s.notify(ctx, *staff, fmt.Sprintf("مشتری %s به خدمت شما امتیاز %d از ۵ داد", u.FullName, in.Score), "/satisfaction")
	}
	writeJSON(w, 201, H{"ok": true, "detail": "از ثبت نظر شما سپاسگزاریم."})
	return nil
}

func (s *Server) satisfactionList(w http.ResponseWriter, r *http.Request, u *User) error {
	wh := &Where{}
	orgScope(wh, u, "x.org_id")
	switch u.Role {
	case CUS:
		wh.Add("x.customer_id=?", u.ID)
	case SUP, DEV:
		wh.Add("x.staff_id=?", u.ID)
	}
	if v := q(r, "staff"); v != "" {
		wh.Add("x.staff_id=?", v)
	}
	if v := q(r, "score"); v != "" {
		wh.Add("x.score=?", v)
	}
	if v := q(r, "from"); v != "" {
		if t, err := ParseJalali(v); err == nil {
			wh.Add("x.created_at >= ?", t)
		}
	}
	if v := q(r, "to"); v != "" {
		if t, err := ParseJalali(v); err == nil {
			wh.Add("x.created_at < ? + INTERVAL 1 DAY", t)
		}
	}
	sel := `x.id, x.target_type, x.target_id, x.score, x.comment, x.created_at, c.full_name AS customer, c.company, st.full_name AS staff,
		COALESCE(k.number, t.key, p.name) AS target`
	base := `FROM satisfaction x LEFT JOIN users c ON c.id=x.customer_id LEFT JOIN users st ON st.id=x.staff_id
		LEFT JOIN tickets k ON x.target_type='ticket' AND k.id=x.target_id LEFT JOIN tasks t ON x.target_type='task' AND t.id=x.target_id
		LEFT JOIN projects p ON x.target_type='project' AND p.id=x.target_id WHERE ` + wh.SQL()
	targets := map[string]string{"ticket": "تیکت", "task": "تسک", "project": "پروژه"}
	if wantsExcel(r) {
		items, err := s.list(r.Context(), "SELECT "+sel+" "+base+" ORDER BY x.created_at DESC", wh.Args...)
		if err != nil {
			return err
		}
		rows := [][]any{}
		sum := 0
		for _, m := range items {
			sum += int(toInt64(m["score"]))
			rows = append(rows, []any{m["created_at"], m["customer"], m["company"], targets[fmt.Sprint(m["target_type"])], m["target"], m["staff"], m["score"], m["comment"]})
		}
		var totals []any
		if len(items) > 0 {
			totals = []any{"میانگین", "", "", "", "", "", fmt.Sprintf("%.2f", float64(sum)/float64(len(items))), ""}
		}
		return s.excel(w, r, u, "گزارش رضایت‌مندی مشتریان", []Col{{"تاریخ", 16}, {"مشتری", 18}, {"شرکت", 18}, {"موضوع", 9}, {"مورد", 16}, {"کارمند", 18}, {"امتیاز", 8}, {"نظر", 40}}, rows, nil, totals, "Satisfaction")
	}
	res, err := s.page(r, sel, base, "x.created_at DESC", wh.Args, 25)
	if err != nil {
		return err
	}
	for _, m := range res["results"].([]map[string]any) {
		m["target_label"] = targets[fmt.Sprint(m["target_type"])]
	}
	summary, _ := s.one(r.Context(), `SELECT count(*) AS n, COALESCE(round(avg(score), 2), 0) AS avg,
		COUNT(CASE WHEN score>=4 THEN 1 END) AS happy, COUNT(CASE WHEN score<=2 THEN 1 END) AS unhappy `+base, wh.Args...)
	dist, _ := s.list(r.Context(), `SELECT x.score, count(*) AS n `+base+` GROUP BY x.score ORDER BY x.score`, wh.Args...)
	res["summary"] = summary
	res["distribution"] = dist
	if u.Is(SA, OM, PM, SV, SUP) {
		// who performed best, and which low scores need a follow-up
		rank, _ := s.list(r.Context(), `SELECT st.id, st.full_name AS staff, st.role, count(*) AS n,
			round(avg(x.score),2) AS avg, COUNT(CASE WHEN x.score<=2 THEN 1 END) AS unhappy,
			COUNT(CASE WHEN x.score>=4 THEN 1 END) AS happy
			`+base+` AND x.staff_id IS NOT NULL GROUP BY st.id, st.role ORDER BY avg DESC, n DESC LIMIT 10`, wh.Args...)
		for _, m := range rank {
			m["role_label"] = RoleLabels[fmt.Sprint(m["role"])]
		}
		concerns, _ := s.list(r.Context(), `SELECT x.id, x.score, x.comment, x.created_at, x.target_type, x.target_id, x.staff_id,
			st.full_name AS staff, c.full_name AS customer, c.company, COALESCE(k.number, t.key, p.name) AS target
			`+base+` AND x.score <= 3 ORDER BY x.created_at DESC LIMIT 12`, wh.Args...)
		for _, m := range concerns {
			m["target_label"] = targets[fmt.Sprint(m["target_type"])]
		}
		res["staff_rank"] = rank
		res["concerns"] = concerns
	}
	writeJSON(w, 200, res)
	return nil
}

// ---------- payments (واریزی‌ها) ----------
func (s *Server) paymentScope(wh *Where, u *User) {
	orgScope(wh, u, "x.org_id")
	if u.Role == CUS {
		wh.Add("x.customer_id=?", u.ID)
	}
}

func (s *Server) paymentList(w http.ResponseWriter, r *http.Request, u *User) error {
	wh := &Where{}
	s.paymentScope(wh, u)
	applied := H{}
	if v := q(r, "status"); v != "" {
		wh.Add("x.status=?", v)
		applied["وضعیت"] = PaymentStatusLabels[v]
	}
	if v := q(r, "customer"); v != "" {
		wh.Add("x.customer_id=?", v)
	}
	if v := q(r, "project"); v != "" {
		wh.Add("x.project_id=?", v)
	}
	if v := NormalizeFA(q(r, "q")); v != "" {
		wh.Add("(lower(x.ref_no) LIKE ? OR lower(c.full_name) LIKE ? OR lower(c.company) LIKE ?)", "%"+v+"%", "%"+v+"%", "%"+v+"%")
	}
	if v := q(r, "from"); v != "" {
		if t, err := ParseJalali(v); err == nil {
			wh.Add("x.paid_on >= ?", t)
			applied["از تاریخ"] = v
		}
	}
	if v := q(r, "to"); v != "" {
		if t, err := ParseJalali(v); err == nil {
			wh.Add("x.paid_on <= ?", t)
			applied["تا تاریخ"] = v
		}
	}
	sel := `x.id, x.amount, x.method, x.ref_no, x.paid_on, x.status, x.note, x.created_at, x.confirmed_at, c.full_name AS customer, c.company,
		p.name AS project, rb.full_name AS recorded_by, cb.full_name AS confirmed_by`
	base := `FROM payments x LEFT JOIN users c ON c.id=x.customer_id LEFT JOIN projects p ON p.id=x.project_id LEFT JOIN users rb ON rb.id=x.recorded_by
		LEFT JOIN users cb ON cb.id=x.confirmed_by WHERE ` + wh.SQL()
	if wantsExcel(r) {
		items, err := s.list(r.Context(), "SELECT "+sel+" "+base+" ORDER BY x.paid_on DESC", wh.Args...)
		if err != nil {
			return err
		}
		rows := [][]any{}
		var total int64
		for _, m := range items {
			if m["status"] == "confirmed" {
				total += toInt64(m["amount"])
			}
			rows = append(rows, []any{m["paid_on"], m["customer"], m["company"], m["project"], m["amount"], PaymentMethods[fmt.Sprint(m["method"])], m["ref_no"], PaymentStatusLabels[fmt.Sprint(m["status"])], m["confirmed_by"], m["note"]})
		}
		return s.excel(w, r, u, "گزارش واریزی‌ها", []Col{{"تاریخ واریز", 12}, {"مشتری", 18}, {"شرکت", 18}, {"پروژه", 18}, {"مبلغ (ریال)", 16}, {"روش", 14}, {"شماره پیگیری", 16}, {"وضعیت", 13}, {"تأییدکننده", 16}, {"توضیح", 26}},
			rows, applied, []any{"جمع تأییدشده", "", "", "", total, "", "", "", "", ""}, "Payments")
	}
	res, err := s.page(r, sel, base, "x.paid_on DESC, x.id DESC", wh.Args, 25)
	if err != nil {
		return err
	}
	for _, m := range res["results"].([]map[string]any) {
		m["status_label"] = PaymentStatusLabels[fmt.Sprint(m["status"])]
		m["method_label"] = PaymentMethods[fmt.Sprint(m["method"])]
	}
	sum, _ := s.one(r.Context(), `SELECT COALESCE(SUM(CASE WHEN x.status='confirmed' THEN x.amount ELSE 0 END),0) AS confirmed,
		COALESCE(SUM(CASE WHEN x.status='pending' THEN x.amount ELSE 0 END),0) AS pending, COUNT(CASE WHEN x.status='pending' THEN 1 END) AS pending_count `+base, wh.Args...)
	res["summary"] = sum
	res["can_manage"] = u.Is(FinanceMgr...)
	writeJSON(w, 200, res)
	return nil
}

func (s *Server) paymentCreate(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Amount     int64  `json:"amount"`
		Method     string `json:"method"`
		RefNo      string `json:"ref_no"`
		PaidOn     string `json:"paid_on"`
		ProjectID  int64  `json:"project_id"`
		CustomerID int64  `json:"customer_id"`
		Note       string `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	errs := map[string]string{}
	if in.Amount <= 0 {
		errs["amount"] = "مبلغ باید بیشتر از صفر باشد."
	}
	if _, ok := PaymentMethods[in.Method]; !ok {
		in.Method = "transfer"
	}
	paid := optDate(in.PaidOn, "paid_on", errs)
	if paid == nil && errs["paid_on"] == "" {
		errs["paid_on"] = "تاریخ واریز لازم است."
	}
	ctx := r.Context()
	customer, status := u.ID, "pending"
	orgID := u.OrgID
	if u.Role != CUS {
		customer = in.CustomerID
		status = "confirmed" // recorded by finance = already verified
		var o *int64
		var role string
		if dbQueryRow(ctx, s.DB, `SELECT org_id, role FROM users WHERE id=?/*$1*/`, in.CustomerID).Scan(&o, &role); role != CUS || (!u.Is(SA) && !is(o, u.OrgID)) {
			errs["customer_id"] = "مشتری را انتخاب کنید."
		} else if o != nil {
			orgID = *o
		}
	}
	if in.ProjectID != 0 {
		var cust *int64
		if dbQueryRow(ctx, s.DB, `SELECT customer_id FROM projects WHERE id=?/*$1*/`, in.ProjectID).Scan(&cust); cust != nil && *cust != customer {
			errs["project_id"] = "این پروژه متعلق به این مشتری نیست."
		}
	}
	if len(errs) > 0 {
		return FieldErr(errs)
	}
	var id int64
	var confirmedBy any
	if status == "confirmed" {
		confirmedBy = u.ID
	}
	err := dbQueryRow(ctx, s.DB, `INSERT INTO payments(org_id, customer_id, project_id, amount, method, ref_no, paid_on, status, note, recorded_by, confirmed_by, confirmed_at)
		VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/,?/*$9*/,?/*$10*/,?/*$11*/, CASE WHEN ?/*$8*/='confirmed' THEN now() END)`,
		orgID, customer, nzID(in.ProjectID), in.Amount, in.Method, strings.TrimSpace(in.RefNo), paid, status, in.Note, u.ID, confirmedBy).Scan(&id)
	if err != nil {
		return err
	}
	if u.Role == CUS {
		rows, _ := dbQuery(ctx, s.DB, `SELECT id FROM users WHERE org_id=?/*$1*/ AND role='org_manager' AND active`, orgID)
		var ids []int64
		for rows.Next() {
			var x int64
			rows.Scan(&x)
			ids = append(ids, x)
		}
		rows.Close()
		for _, x := range ids {
			s.notify(ctx, x, fmt.Sprintf("واریزی جدید %s ریال از %s در انتظار تأیید", formatMoney(in.Amount), u.FullName), "/payments")
		}
	}
	s.audit(r, u, "finance", "ثبت واریزی", "payment", fmt.Sprint(id), formatMoney(in.Amount))
	writeJSON(w, 201, H{"id": id})
	return nil
}

func (s *Server) paymentDecide(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	if in.Status != "confirmed" && in.Status != "rejected" {
		return Bad("نتیجه معتبر نیست.")
	}
	wh := &Where{}
	orgScope(wh, u, "org_id")
	wh.Add("id=?", id)
	var cust int64
	var amount int64
	args := append([]any{in.Status, in.Note, u.ID}, wh.Args...)
	where := shift(wh, 3)
	if err := dbUpdateReturning(r.Context(), s.DB,
		`UPDATE payments SET status=?/*$1*/, note=CASE WHEN ?/*$2*/<>'' THEN ?/*$2*/ ELSE note END, confirmed_by=?/*$3*/, confirmed_at=now() WHERE `+where,
		`SELECT customer_id, amount FROM payments WHERE `+where, args...).Scan(&cust, &amount); err != nil {
		return ErrNotFound
	}
	s.notify(r.Context(), cust, fmt.Sprintf("واریزی %s ریال شما %s", formatMoney(amount), PaymentStatusLabels[in.Status]), "/payments")
	s.audit(r, u, "finance", "بررسی واریزی", "payment", fmt.Sprint(id), PaymentStatusLabels[in.Status])
	writeJSON(w, 200, H{"ok": true})
	return nil
}

func formatMoney(v int64) string {
	s := fmt.Sprint(v)
	n := len(s)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (n-i)%3 == 0 {
			b.WriteRune(',')
		}
		b.WriteRune(c)
	}
	return b.String()
}
