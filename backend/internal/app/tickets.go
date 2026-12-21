package app

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func ticketScope(wh *Where, u *User) {
	switch u.Role {
	case SA:
	case CUS:
		wh.Add("k.customer_id=?", u.ID)
	default:
		wh.Add("(k.customer_id=? OR k.assignee_id=? OR k.task_id IN (SELECT id FROM tasks WHERE assignee_id=? OR creator_id=? OR current_holder_id=?))",
			u.ID, u.ID, u.ID, u.ID, u.ID)
	}
}

const ticketCols = `k.id, k.number, k.subject, k.category, k.priority, k.status, k.org_id, k.customer_id, c.full_name AS customer, c.company,
	k.assignee_id, a.full_name AS assignee, k.project_id, p.name AS project, k.task_id, t.key AS task_key, t.status AS task_status,
	k.created_at, k.updated_at, k.first_response_at, k.closed_at,
	(SELECT count(*) FROM ticket_messages m WHERE m.ticket_id=k.id AND NOT m.internal) AS replies,
	(SELECT score FROM satisfaction s WHERE s.target_type='ticket' AND s.target_id=k.id LIMIT 1) AS rating`

const ticketJoins = ` FROM tickets k LEFT JOIN users c ON c.id=k.customer_id LEFT JOIN users a ON a.id=k.assignee_id
	LEFT JOIN projects p ON p.id=k.project_id LEFT JOIN tasks t ON t.id=k.task_id`

func labelTicket(m map[string]any) {
	m["status_label"] = TicketStatusLabels[fmt.Sprint(m["status"])]
	m["priority_label"] = PriorityLabels[fmt.Sprint(m["priority"])]
}

func (s *Server) ticketList(w http.ResponseWriter, r *http.Request, u *User) error {
	wh := &Where{}
	ticketScope(wh, u)
	applied := H{}
	if v := NormalizeFA(q(r, "q")); v != "" {
		for _, word := range strings.Fields(v) {
			wh.Add("k.search_text LIKE ?", "%"+word+"%")
		}
		applied["جستجو"] = q(r, "q")
	}
	if v := qList(r, "status"); len(v) > 0 {
		wh.Add("k.status IN (?)", v)
		applied["وضعیت"] = strings.Join(v, "، ")
	}
	if v := q(r, "priority"); v != "" {
		wh.Add("k.priority=?", v)
	}
	if v := q(r, "assignee"); v != "" {
		wh.Add("k.assignee_id=?", v)
	}
	switch q(r, "box") {
	case "mine":
		wh.Add("k.assignee_id=?", u.ID)
	case "unassigned":
		wh.Add("k.assignee_id IS NULL AND k.status<>'closed'")
	case "open":
		wh.Add("k.status<>'closed'")
	}
	if v := q(r, "from"); v != "" {
		if t, err := ParseJalali(v); err == nil {
			wh.Add("k.created_at >= ?", t)
			applied["از تاریخ"] = v
		}
	}
	if v := q(r, "to"); v != "" {
		if t, err := ParseJalali(v); err == nil {
			wh.Add("k.created_at < ? + INTERVAL 1 DAY", t)
			applied["تا تاریخ"] = v
		}
	}
	base := ticketJoins + " WHERE " + wh.SQL()
	order := "CASE WHEN k.status='closed' THEN 1 ELSE 0 END, FIELD(k.priority,'critical','high','medium','low'), k.created_at DESC"
	if wantsExcel(r) {
		items, err := s.list(r.Context(), fmt.Sprintf("SELECT %s %s ORDER BY %s LIMIT %d", ticketCols, base, order, s.Cfg.ExportMaxRows), wh.Args...)
		if err != nil {
			return err
		}
		rows := [][]any{}
		for _, m := range items {
			labelTicket(m)
			rows = append(rows, []any{m["number"], m["subject"], m["category"], m["customer"], m["company"], m["assignee"], m["status_label"], m["priority_label"],
				m["created_at"], m["first_response_at"], m["closed_at"], m["task_key"], m["rating"]})
		}
		return s.excel(w, r, u, "گزارش تیکت‌ها", []Col{{"شماره", 12}, {"موضوع", 34}, {"دسته", 12}, {"مشتری", 16}, {"شرکت", 16}, {"کارشناس", 16}, {"وضعیت", 13},
			{"اولویت", 8}, {"ایجاد", 16}, {"اولین پاسخ", 16}, {"بسته شدن", 16}, {"تسک", 10}, {"رضایت", 7}}, rows, applied, nil, "Tickets")
	}
	res, err := s.page(r, ticketCols, base, order, wh.Args, 25)
	if err != nil {
		return err
	}
	for _, m := range res["results"].([]map[string]any) {
		labelTicket(m)
	}
	writeJSON(w, 200, res)
	return nil
}

func (s *Server) findTicket(ctx context.Context, u *User, id int64) (map[string]any, error) {
	wh := &Where{}
	ticketScope(wh, u)
	wh.Add("k.id=?", id)
	m, err := s.one(ctx, "SELECT "+ticketCols+", k.body, k.resolution"+ticketJoins+" WHERE "+wh.SQL(), wh.Args...)
	if err != nil {
		return nil, err
	}
	labelTicket(m)
	return m, nil
}

func (s *Server) ticketGet(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	m, err := s.findTicket(r.Context(), u, id)
	if err != nil {
		return err
	}
	mq := `SELECT m.id, m.body, m.internal, m.created_at, u.full_name AS author, u.role AS author_role FROM ticket_messages m LEFT JOIN users u ON u.id=m.author_id WHERE m.ticket_id=?/*$1*/
		AND NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=?/*$2*/ AND d.kind='ticket_message' AND d.message_id=m.id)`
	if u.Role == CUS {
		mq += " AND NOT m.internal"
	}
	msgs, _ := s.list(r.Context(), mq+" ORDER BY m.created_at", id, u.ID)
	for _, x := range msgs {
		x["author_role"] = RoleLabels[fmt.Sprint(x["author_role"])]
	}
	desk := u.Is(TicketDesk...)
	closed := m["status"] == "closed"
	writeJSON(w, 200, H{"ticket": m, "messages": msgs, "actions": H{
		"reply":     !closed || desk,
		"internal":  desk,
		"assign":    desk,
		"close":     desk && !closed,
		"reopen":    closed && (desk || u.Role == CUS),
		"to_task":   desk && m["task_id"] == nil,
		"escalate":  desk,
		"rate":      u.Role == CUS && (closed || m["status"] == "answered") && m["rating"] == nil,
		"statuses":  choices(TicketStatusLabels, []string{"open", "in_progress", "waiting_customer", "answered", "closed"}),
		"set_state": desk,
	}})
	return nil
}

func (s *Server) ticketCreate(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Subject    string `json:"subject"`
		Body       string `json:"body"`
		Category   string `json:"category"`
		Priority   string `json:"priority"`
		ProjectID  int64  `json:"project_id"`
		CustomerID int64  `json:"customer_id"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	errs := map[string]string{}
	if strings.TrimSpace(in.Subject) == "" {
		errs["subject"] = "موضوع تیکت لازم است."
	}
	if strings.TrimSpace(in.Body) == "" {
		errs["body"] = "شرح مشکل را بنویسید."
	}
	if _, ok := PriorityLabels[in.Priority]; !ok {
		in.Priority = "medium"
	}
	customer := u.ID
	orgID := u.OrgID
	if u.Role != CUS {
		if in.CustomerID == 0 {
			errs["customer_id"] = "مشتری را انتخاب کنید."
		} else {
			var o *int64
			var role string
			if dbQueryRow(ctx, s.DB, `SELECT org_id, role FROM users WHERE id=?/*$1*/`, in.CustomerID).Scan(&o, &role); role != CUS || (!u.Is(SA) && !is(o, u.OrgID)) {
				errs["customer_id"] = "مشتری معتبر نیست."
			} else if o != nil {
				orgID = *o
			}
		}
		customer = in.CustomerID
	}
	if len(errs) > 0 {
		return FieldErr(errs)
	}
	var id int64
	err := dbQueryRow(ctx, s.DB, `INSERT INTO tickets(org_id, number, customer_id, project_id, subject, body, category, priority, search_text)
		VALUES (?/*$1*/, CONCAT('TMP-', UUID()), ?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/)`, orgID, customer, nzID(in.ProjectID), strings.TrimSpace(in.Subject), in.Body,
		strings.TrimSpace(in.Category), in.Priority, NormalizeFA(in.Subject+" "+in.Category+" "+in.Body)).Scan(&id)
	if err != nil {
		return err
	}
	y, _, _ := ToJalali(time.Now())
	number := fmt.Sprintf("TK-%d-%05d", y, id)
	dbExec(ctx, s.DB, `UPDATE tickets SET number=?/*$2*/, search_text=CONCAT(?/*$3*/, ' ', search_text) WHERE id=?/*$1*/`, id, number, strings.ToLower(number))
	rows, _ := dbQuery(ctx, s.DB, `SELECT id FROM users WHERE org_id=?/*$1*/ AND role='support' AND active`, orgID)
	var ids []int64
	for rows.Next() {
		var x int64
		rows.Scan(&x)
		ids = append(ids, x)
	}
	rows.Close()
	for _, x := range ids {
		if x != u.ID {
			s.notify(ctx, x, fmt.Sprintf("تیکت جدید %s: %s", number, in.Subject), fmt.Sprintf("/tickets/%d", id))
		}
	}
	s.audit(r, u, "ticket", "ثبت تیکت", "ticket", number, in.Subject)
	writeJSON(w, 201, H{"id": id, "number": number})
	return nil
}

func (s *Server) ticketReply(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	t, err := s.findTicket(r.Context(), u, id)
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
		return FieldErr(map[string]string{"body": "متن پیام خالی است."})
	}
	ctx := r.Context()
	desk := u.Is(TicketDesk...)
	if !desk {
		in.Internal = false
	}
	if t["status"] == "closed" && !desk {
		return Bad("این تیکت بسته شده است؛ برای ادامه آن را بازگشایی کنید.")
	}
	if _, err := dbExec(ctx, s.DB, `INSERT INTO ticket_messages(ticket_id, author_id, body, internal) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/)`, id, u.ID, in.Body, in.Internal); err != nil {
		return err
	}
	link := fmt.Sprintf("/tickets/%d", id)
	switch {
	case desk && !in.Internal:
		dbExec(ctx, s.DB, `UPDATE tickets SET status='answered', first_response_at=COALESCE(first_response_at, now()),
			assignee_id=COALESCE(assignee_id, ?/*$2*/), updated_at=now() WHERE id=?/*$1*/`, id, u.ID)
		if cust := toInt64(t["customer_id"]); cust != 0 && cust != u.ID {
			s.notify(ctx, cust, fmt.Sprintf("پاسخ جدید به تیکت %s", t["number"]), link)
		}
	case u.Role == CUS:
		dbExec(ctx, s.DB, `UPDATE tickets SET status=CASE WHEN status IN ('answered','waiting_customer') THEN 'open' ELSE status END, updated_at=now() WHERE id=?/*$1*/`, id)
		if a := toInt64(t["assignee_id"]); a != 0 && a != u.ID {
			s.notify(ctx, a, fmt.Sprintf("پیام جدید مشتری در تیکت %s", t["number"]), link)
		}
	default:
		dbExec(ctx, s.DB, `UPDATE tickets SET updated_at=now() WHERE id=?/*$1*/`, id)
		if cust := toInt64(t["customer_id"]); cust != 0 && cust != u.ID {
			s.notify(ctx, cust, fmt.Sprintf("پاسخ جدید در تیکت %s", t["number"]), link)
		}
		if a := toInt64(t["assignee_id"]); a != 0 && a != u.ID {
			s.notify(ctx, a, fmt.Sprintf("پاسخ جدید در تیکت %s", t["number"]), link)
		}
	}
	writeJSON(w, 201, H{"ok": true})
	return nil
}

func (s *Server) ticketUpdate(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	t, err := s.findTicket(r.Context(), u, id)
	if err != nil {
		return err
	}
	var in struct {
		Status     string  `json:"status"`
		AssigneeID *int64  `json:"assignee_id"`
		Priority   string  `json:"priority"`
		Category   *string `json:"category"`
		Resolution *string `json:"resolution"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	desk := u.Is(TicketDesk...)
	if !desk {
		if u.Role == CUS && in.Status == "open" && t["status"] == "closed" {
			dbExec(ctx, s.DB, `UPDATE tickets SET status='open', closed_at=NULL, updated_at=now() WHERE id=?/*$1*/`, id)
			writeJSON(w, 200, H{"ok": true})
			return nil
		}
		return ErrForbidden
	}
	sets := &Where{}
	var cols []string
	set := func(c string, v any) { cols = append(cols, c+"="+sets.Next(v)) }
	if _, ok := TicketStatusLabels[in.Status]; ok && in.Status != t["status"] {
		set("status", in.Status)
		if in.Status == "closed" {
			cols = append(cols, "closed_at=now()")
		} else {
			cols = append(cols, "closed_at=NULL")
		}
	}
	if in.AssigneeID != nil {
		if *in.AssigneeID == 0 {
			set("assignee_id", nil)
		} else {
			set("assignee_id", *in.AssigneeID)
			if *in.AssigneeID != u.ID {
				s.notify(ctx, *in.AssigneeID, fmt.Sprintf("تیکت %s به شما سپرده شد", t["number"]), fmt.Sprintf("/tickets/%d", id))
			}
		}
	}
	if _, ok := PriorityLabels[in.Priority]; ok {
		set("priority", in.Priority)
	}
	if in.Category != nil {
		set("category", strings.TrimSpace(*in.Category))
	}
	if in.Resolution != nil {
		set("resolution", *in.Resolution)
	}
	if len(cols) == 0 {
		writeJSON(w, 200, H{"ok": true})
		return nil
	}
	args := append(sets.Args, id)
	if _, err := dbExec(ctx, s.DB, fmt.Sprintf("UPDATE tickets SET %s, updated_at=now() WHERE id=$%d", strings.Join(cols, ", "), len(args)), args...); err != nil {
		return err
	}
	if in.Status == "closed" {
		if cust := toInt64(t["customer_id"]); cust != 0 && cust != u.ID {
			s.notify(ctx, cust, fmt.Sprintf("تیکت %s بسته شد. لطفاً رضایت خود را ثبت کنید.", t["number"]), fmt.Sprintf("/tickets/%d", id))
		}
		s.learnFromTicket(ctx, id)
	}
	writeJSON(w, 200, H{"ok": true})
	return nil
}

// ---------- mailbox ----------
func (s *Server) mailList(w http.ResponseWriter, r *http.Request, u *User) error {
	wh := &Where{}
	box := q(r, "box")
	qv := NormalizeFA(q(r, "q"))
	if qv != "" || box == "all" {
		wh.Add("(m.to_id=? OR m.from_id=?)", u.ID, u.ID)
	} else {
		switch box {
		case "sent":
			wh.Add("m.from_id=? AND NOT m.archived_by_sender", u.ID)
		case "archive":
			wh.Add("((m.to_id=? AND m.archived_by_recipient) OR (m.from_id=? AND m.archived_by_sender))", u.ID, u.ID)
		default:
			wh.Add("m.to_id=? AND NOT m.archived_by_recipient", u.ID)
		}
	}
	wh.Add("NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=? AND d.kind='mail' AND d.message_id=m.id)", u.ID)
	if qv != "" {
		pat := "%" + qv + "%"
		wh.Add("(lower(m.subject) LIKE ? OR lower(m.body) LIKE ? OR lower(COALESCE(f.full_name,'')) LIKE ? OR lower(COALESCE(t.full_name,'')) LIKE ?)", pat, pat, pat, pat)
	}
	res, err := s.page(r, `m.id, m.subject, left(m.body, 140) AS preview, m.read_at, m.created_at, m.ticket_id, f.full_name AS from_name, f.role AS from_role, t.full_name AS to_name`,
		`FROM mails m LEFT JOIN users f ON f.id=m.from_id LEFT JOIN users t ON t.id=m.to_id WHERE `+wh.SQL(), "m.created_at DESC", wh.Args, 25)
	if err != nil {
		return err
	}
	var unread int
	dbQueryRow(r.Context(), s.DB, `SELECT count(*) FROM mails m WHERE m.to_id=?/*$1*/ AND m.read_at IS NULL AND NOT m.archived_by_recipient
		AND NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=?/*$1*/ AND d.kind='mail' AND d.message_id=m.id)`, u.ID).Scan(&unread)
	res["unread"] = unread
	writeJSON(w, 200, res)
	return nil
}

func (s *Server) mailGet(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	m, err := s.one(r.Context(), `SELECT m.id, m.subject, m.body, m.read_at, m.created_at, m.ticket_id, m.parent_id, m.from_id, m.to_id,
		f.full_name AS from_name, f.role AS from_role, t.full_name AS to_name FROM mails m LEFT JOIN users f ON f.id=m.from_id LEFT JOIN users t ON t.id=m.to_id
		WHERE m.id=?/*$1*/ AND (m.from_id=?/*$2*/ OR m.to_id=?/*$2*/)
		AND NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=?/*$2*/ AND d.kind='mail' AND d.message_id=m.id)`, id, u.ID)
	if err != nil {
		return err
	}
	if toInt64(m["to_id"]) == u.ID && m["read_at"] == nil {
		dbExec(r.Context(), s.DB, `UPDATE mails SET read_at=now() WHERE id=?/*$1*/`, id)
	}
	m["from_role"] = RoleLabels[fmt.Sprint(m["from_role"])]
	thread, _ := s.list(r.Context(), `SELECT m.id, m.subject, m.body, m.created_at, f.full_name AS from_name FROM mails m LEFT JOIN users f ON f.id=m.from_id
		WHERE (m.parent_id=?/*$1*/ OR m.id=?/*$2*/) AND m.id<>?/*$1*/ AND (m.from_id=?/*$3*/ OR m.to_id=?/*$3*/)
		AND NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=?/*$3*/ AND d.kind='mail' AND d.message_id=m.id)
		ORDER BY m.created_at`, id, m["parent_id"], u.ID)
	writeJSON(w, 200, H{"mail": m, "thread": thread})
	return nil
}

func (s *Server) mailSend(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		ToID     int64  `json:"to_id"`
		Subject  string `json:"subject"`
		Body     string `json:"body"`
		ParentID int64  `json:"parent_id"`
		TicketID int64  `json:"ticket_id"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	errs := map[string]string{}
	if strings.TrimSpace(in.Subject) == "" {
		errs["subject"] = "موضوع لازم است."
	}
	if strings.TrimSpace(in.Body) == "" {
		errs["body"] = "متن پیام خالی است."
	}
	var o *int64
	var role, toName string
	if err := dbQueryRow(ctx, s.DB, `SELECT org_id, role, full_name FROM users WHERE id=?/*$1*/ AND active`, in.ToID).Scan(&o, &role, &toName); err != nil {
		errs["to_id"] = "گیرنده را انتخاب کنید."
	} else if !u.Is(SA) && !is(o, u.OrgID) {
		errs["to_id"] = "گیرنده عضو سازمان شما نیست."
	} else if u.Role == CUS && !contains([]string{SUP, SV, PM, OM}, role) {
		errs["to_id"] = "مشتری با کارشناس پشتیبانی، ناظر یا مدیران مکاتبه می‌کند."
	}
	if len(errs) > 0 {
		return FieldErr(errs)
	}
	var id int64
	err := dbQueryRow(ctx, s.DB, `INSERT INTO mails(org_id, from_id, to_id, subject, body, parent_id, ticket_id) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/)`,
		nzID(u.OrgID), u.ID, in.ToID, strings.TrimSpace(in.Subject), in.Body, nzID(in.ParentID), nzID(in.TicketID)).Scan(&id)
	if err != nil {
		return err
	}
	// Only notify the recipient (incoming only; never notify the sender).
	if in.ToID > 0 && in.ToID != u.ID {
		detail := fmt.Sprintf("/mail/%d", id)
		s.notify(ctx, in.ToID, fmt.Sprintf("نامه جدید از %s: %s", u.FullName, strings.TrimSpace(in.Subject)), detail)
	}
	s.emailMailDetails(id)
	writeJSON(w, 201, H{"id": id})
	return nil
}

func (s *Server) mailArchive(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	dbExec(r.Context(), s.DB, `UPDATE mails SET archived_by_recipient = archived_by_recipient OR to_id=?/*$2*/, archived_by_sender = archived_by_sender OR from_id=?/*$2*/ WHERE id=?/*$1*/`, id, u.ID)
	writeJSON(w, 200, H{"ok": true})
	return nil
}
