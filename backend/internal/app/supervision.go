package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func orgScope(wh *Where, u *User, col string) {
	if !u.Is(SA) {
		wh.Add(col+"=?", u.OrgID)
	}
}

// ---------- letters (نامه‌ها) ----------
func (s *Server) letterList(w http.ResponseWriter, r *http.Request, u *User) error {
	wh := &Where{}
	orgScope(wh, u, "l.org_id")
	if !u.Is(SA) {
		wh.Add("(l.from_id=? OR l.reviewer_id=?)", u.ID, u.ID)
	}
	wh.Add("NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=? AND d.kind='letter' AND d.message_id=l.id)", u.ID)
	if v := q(r, "status"); v != "" {
		wh.Add("l.status=?", v)
	}
	if v := NormalizeFA(q(r, "q")); v != "" {
		wh.Add("(lower(l.title) LIKE ? OR lower(l.body) LIKE ? OR lower(l.number) LIKE ?)", "%"+v+"%", "%"+v+"%", "%"+v+"%")
	}
	sel := `l.id, l.number, l.title, l.kind, l.status, l.review_note, l.created_at, l.reviewed_at, f.full_name AS from_name, f.role AS from_role, rv.full_name AS reviewer,
		(SELECT count(*) FROM letter_attachments la WHERE la.letter_id=l.id) AS attach_count`
	base := `FROM letters l LEFT JOIN users f ON f.id=l.from_id LEFT JOIN users rv ON rv.id=l.reviewer_id WHERE ` + wh.SQL()
	if wantsExcel(r) {
		items, err := s.list(r.Context(), "SELECT "+sel+" "+base+" ORDER BY l.created_at DESC", wh.Args...)
		if err != nil {
			return err
		}
		rows := [][]any{}
		for _, m := range items {
			rows = append(rows, []any{m["number"], m["title"], LetterKinds[fmt.Sprint(m["kind"])], m["from_name"], LetterStatusLabels[fmt.Sprint(m["status"])], m["reviewer"], m["created_at"], m["reviewed_at"], m["review_note"]})
		}
		return s.excel(w, r, u, "دفتر نامه‌ها", []Col{{"شماره", 14}, {"عنوان", 34}, {"نوع", 10}, {"فرستنده", 18}, {"وضعیت", 14}, {"بررسی‌کننده", 18}, {"تاریخ", 16}, {"تاریخ بررسی", 16}, {"نظر", 30}}, rows, nil, nil, "Letters")
	}
	res, err := s.page(r, sel, base, "CASE WHEN l.status IN ('submitted','under_review') THEN 0 ELSE 1 END, l.created_at DESC", wh.Args, 25)
	if err != nil {
		return err
	}
	for _, m := range res["results"].([]map[string]any) {
		m["status_label"] = LetterStatusLabels[fmt.Sprint(m["status"])]
		m["kind_label"] = LetterKinds[fmt.Sprint(m["kind"])]
		m["from_role"] = RoleLabels[fmt.Sprint(m["from_role"])]
	}
	writeJSON(w, 200, res)
	return nil
}

func (s *Server) letterGet(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	wh := &Where{}
	orgScope(wh, u, "l.org_id")
	if !u.Is(SA) {
		wh.Add("(l.from_id=? OR l.reviewer_id=?)", u.ID, u.ID)
	}
	wh.Add("NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=? AND d.kind='letter' AND d.message_id=l.id)", u.ID)
	wh.Add("l.id=?", id)
	m, err := s.one(r.Context(), `SELECT l.*, f.full_name AS from_name, rv.full_name AS reviewer FROM letters l LEFT JOIN users f ON f.id=l.from_id LEFT JOIN users rv ON rv.id=l.reviewer_id WHERE `+wh.SQL(), wh.Args...)
	if err != nil {
		return err
	}
	m["status_label"] = LetterStatusLabels[fmt.Sprint(m["status"])]
	m["kind_label"] = LetterKinds[fmt.Sprint(m["kind"])]
	m["can_review"] = u.Is(SA, OM, SV) && contains([]string{"submitted", "under_review"}, fmt.Sprint(m["status"]))
	atts, _ := s.list(r.Context(), `SELECT a.id, a.filename, a.content_type, a.size_bytes, a.created_at, us.full_name AS uploader
		FROM letter_attachments a LEFT JOIN users us ON us.id=a.uploader_id
		WHERE a.letter_id=?/*$1*/ ORDER BY a.created_at`, id)
	m["attachments"] = atts
	dbExec(r.Context(), s.DB, `UPDATE notifications SET read_at=now() WHERE user_id=?/*$1*/ AND link=?/*$2*/ AND read_at IS NULL`, u.ID, fmt.Sprintf("/letters/%d", id))
	writeJSON(w, 200, m)
	return nil
}

// findLetterID checks that the user can access a letter and returns its id.
func (s *Server) findLetterID(ctx context.Context, u *User, id int64) (int64, error) {
	wh := &Where{}
	orgScope(wh, u, "l.org_id")
	if !u.Is(SA) {
		wh.Add("(l.from_id=? OR l.reviewer_id=?)", u.ID, u.ID)
	}
	wh.Add("l.id=?", id)
	var found int64
	if err := dbQueryRow(ctx, s.DB, `SELECT l.id FROM letters l WHERE `+wh.SQL(), wh.Args...).Scan(&found); err != nil {
		return 0, ErrNotFound
	}
	return found, nil
}

// letterUpload attaches a single JPG image (up to 500 KB) to a letter.
func (s *Server) letterUpload(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if _, err := s.findLetterID(r.Context(), u, id); err != nil {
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
	original := safeFileName(hdr.Filename)
	stored := fmt.Sprintf("letter_%d_%d.jpg", id, time.Now().UnixNano())
	dir := s.attachStore()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	dst := filepath.Join(dir, stored)
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		return err
	}
	written := int64(len(data))
	var aid int64
	if err := dbQueryRow(r.Context(), s.DB, `INSERT INTO letter_attachments(letter_id, uploader_id, filename, stored_name, content_type, size_bytes)
		VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/)`,
		id, u.ID, original, stored, "image/jpeg", written).Scan(&aid); err != nil {
		os.Remove(dst)
		return err
	}
	s.audit(r, u, "letter", "پیوست تصویر نامه", "letter", fmt.Sprint(id), original)
	writeJSON(w, 201, H{"id": aid, "filename": original, "size": written})
	return nil
}

// letterAttachments lists all attached images on a letter.
func (s *Server) letterAttachments(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if _, err := s.findLetterID(r.Context(), u, id); err != nil {
		return err
	}
	items, _ := s.list(r.Context(), `SELECT a.id, a.filename, a.content_type, a.size_bytes, a.created_at, us.full_name AS uploader
		FROM letter_attachments a LEFT JOIN users us ON us.id=a.uploader_id
		WHERE a.letter_id=?/*$1*/ ORDER BY a.created_at`, id)
	writeJSON(w, 200, H{"results": items})
	return nil
}

// letterAttachmentFile streams a letter attachment back to the browser.
func (s *Server) letterAttachmentFile(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if _, err := s.findLetterID(r.Context(), u, id); err != nil {
		return err
	}
	aid, err := pathID(r, "aid")
	if err != nil {
		return err
	}
	var stored, name, ctype string
	if err := dbQueryRow(r.Context(), s.DB, `SELECT stored_name, filename, content_type FROM letter_attachments WHERE id=?/*$1*/ AND letter_id=?/*$2*/`, aid, id).Scan(&stored, &name, &ctype); err != nil {
		return ErrNotFound
	}
	f, err := os.Open(filepath.Join(s.attachStore(), stored))
	if err != nil {
		return ErrNotFound
	}
	defer f.Close()
	if ctype == "" {
		ctype = "image/jpeg"
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Content-Disposition", "inline; filename*=UTF-8''"+urlEscape(name))
	io.Copy(w, f)
	return nil
}

func (s *Server) letterCreate(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Title, Body, Kind string
		ReviewerID        int64 `json:"reviewer_id"`
		HasAttachment     bool  `json:"has_attachment"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	if strings.TrimSpace(in.Title) == "" || (strings.TrimSpace(in.Body) == "" && !in.HasAttachment) {
		return FieldErr(map[string]string{"title": "عنوان و متن یا تصویر نامه لازم است."})
	}
	if _, ok := LetterKinds[in.Kind]; !ok {
		in.Kind = "internal"
	}
	ctx := r.Context()
	if in.ReviewerID == 0 {
		dbQueryRow(ctx, s.DB, `SELECT id FROM users WHERE org_id=?/*$1*/ AND role='supervisor' AND active AND (?/*$2*/=0 OR unit_id=?/*$2*/) ORDER BY id LIMIT 1`, u.OrgID, u.UnitID).Scan(&in.ReviewerID)
	}
	var id int64
	err := dbQueryRow(ctx, s.DB, `INSERT INTO letters(org_id, number, title, body, kind, from_id, reviewer_id) VALUES (?/*$1*/,CONCAT('TMP-', UUID()),?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/)`,
		u.OrgID, strings.TrimSpace(in.Title), in.Body, in.Kind, u.ID, nzID(in.ReviewerID)).Scan(&id)
	if err != nil {
		return err
	}
	y, _, _ := ToJalali(time.Now())
	number := fmt.Sprintf("%d/ن/%05d", y, id)
	dbExec(ctx, s.DB, `UPDATE letters SET number=?/*$2*/ WHERE id=?/*$1*/`, id, number)
	// Notify the chosen reviewer and any active super admin (never notify the sender).
	detail := fmt.Sprintf("/letters/%d", id)
	msg := fmt.Sprintf("نامه جدید %s دریافت شد.", number)
	if in.ReviewerID > 0 && in.ReviewerID != u.ID {
		s.notify(ctx, in.ReviewerID, msg, detail)
	}
	if rows, err := s.list(ctx, `SELECT id FROM users WHERE role='super_admin' AND active`); err == nil {
		for _, row := range rows {
			var sid int64
			switch v := row["id"].(type) {
			case int64:
				sid = v
			case int:
				sid = int64(v)
			}
			if sid > 0 && sid != u.ID && sid != in.ReviewerID {
				s.notify(ctx, sid, msg, detail)
			}
		}
	}
	s.emailLetterDetails(id)
	writeJSON(w, 201, H{"id": id, "number": number})
	return nil
}

func (s *Server) letterReview(w http.ResponseWriter, r *http.Request, u *User) error {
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
	if !contains([]string{"under_review", "approved", "rejected", "returned"}, in.Status) {
		return Bad("نتیجه بررسی معتبر نیست.")
	}
	wh := &Where{}
	orgScope(wh, u, "org_id")
	wh.Add("id=?", id)
	var from int64
	var number string
	args := append([]any{in.Status, in.Note, u.ID}, wh.Args...)
	where := shift(wh, 3)
	if err := dbUpdateReturning(r.Context(), s.DB,
		`UPDATE letters SET status=?/*$1*/, review_note=?/*$2*/, reviewer_id=?/*$3*/, reviewed_at=now() WHERE `+where,
		`SELECT from_id, number FROM letters WHERE `+where, args...).Scan(&from, &number); err != nil {
		return ErrNotFound
	}
	// Only notify the letter's sender about the review result (never the reviewer).
	if from > 0 && from != u.ID {
		detail := fmt.Sprintf("/letters/%d", id)
		s.notify(r.Context(), from, fmt.Sprintf("نامه %s: %s", number, LetterStatusLabels[in.Status]), detail)
	}
	writeJSON(w, 200, H{"ok": true})
	return nil
}

// shift renumbers a Where's placeholders after n leading args.
func shift(wh *Where, n int) string {
	sql := wh.SQL()
	for i := len(wh.Args); i >= 1; i-- {
		sql = strings.ReplaceAll(sql, fmt.Sprintf("?/*$%d*/", i), fmt.Sprintf("?/*$%d*/", i+n))
	}
	return sql
}

// ---------- code reviews (بررسی پروژه‌های سورس) ----------
func (s *Server) reviewList(w http.ResponseWriter, r *http.Request, u *User) error {
	wh := &Where{}
	orgScope(wh, u, "c.org_id")
	if !u.Is(SA, OM, PM, SV) {
		wh.Add("(c.submitter_id=? OR c.reviewer_id=?)", u.ID, u.ID)
	}
	if v := q(r, "status"); v != "" {
		wh.Add("c.status=?", v)
	}
	if v := q(r, "project"); v != "" {
		wh.Add("c.project_id=?", v)
	}
	sel := `c.id, c.title, c.repo_url, c.branch, c.commit_ref, c.description, c.status, c.score, c.review_note, c.created_at, c.reviewed_at,
		p.name AS project, t.key AS task_key, sb.full_name AS submitter, rv.full_name AS reviewer`
	base := `FROM code_reviews c LEFT JOIN projects p ON p.id=c.project_id LEFT JOIN tasks t ON t.id=c.task_id
		LEFT JOIN users sb ON sb.id=c.submitter_id LEFT JOIN users rv ON rv.id=c.reviewer_id WHERE ` + wh.SQL()
	if wantsExcel(r) {
		items, err := s.list(r.Context(), "SELECT "+sel+" "+base+" ORDER BY c.created_at DESC", wh.Args...)
		if err != nil {
			return err
		}
		rows := [][]any{}
		for _, m := range items {
			rows = append(rows, []any{m["title"], m["project"], m["task_key"], m["submitter"], m["repo_url"], m["branch"], ReviewStatusLabels[fmt.Sprint(m["status"])], m["score"], m["reviewer"], m["created_at"], m["review_note"]})
		}
		return s.excel(w, r, u, "بررسی سورس‌ها", []Col{{"عنوان", 28}, {"پروژه", 18}, {"تسک", 10}, {"ارسال‌کننده", 16}, {"مخزن", 30}, {"شاخه", 12}, {"وضعیت", 14}, {"امتیاز", 7}, {"بررسی‌کننده", 16}, {"تاریخ", 16}, {"نظر", 30}}, rows, nil, nil, "CodeReviews")
	}
	res, err := s.page(r, sel, base, "CASE WHEN c.status='pending' THEN 0 ELSE 1 END, c.created_at DESC", wh.Args, 25)
	if err != nil {
		return err
	}
	for _, m := range res["results"].([]map[string]any) {
		m["status_label"] = ReviewStatusLabels[fmt.Sprint(m["status"])]
	}
	res["can_review"] = u.Is(SA, OM, SV, PM)
	writeJSON(w, 200, res)
	return nil
}

func (s *Server) reviewCreate(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Title       string `json:"title"`
		RepoURL     string `json:"repo_url"`
		Branch      string `json:"branch"`
		CommitRef   string `json:"commit_ref"`
		Description string `json:"description"`
		ProjectID   int64  `json:"project_id"`
		TaskKey     string `json:"task_key"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	errs := map[string]string{}
	if strings.TrimSpace(in.Title) == "" {
		errs["title"] = "عنوان بررسی سورس را وارد کنید."
	}
	if strings.TrimSpace(in.RepoURL) == "" {
		errs["repo_url"] = "آدرس مخزن (Git) را وارد کنید."
	}
	if len(errs) > 0 {
		return FieldErr(errs)
	}
	ctx := r.Context()
	var taskID any
	if in.TaskKey != "" {
		t, err := s.findTask(ctx, u, strings.TrimSpace(in.TaskKey))
		if err != nil {
			return FieldErr(map[string]string{"task_key": "تسک یافت نشد."})
		}
		taskID = t.ID
		if in.ProjectID == 0 && t.ProjectID != nil {
			in.ProjectID = *t.ProjectID
		}
	}
	var id int64
	err := dbQueryRow(ctx, s.DB, `INSERT INTO code_reviews(org_id, project_id, task_id, submitter_id, title, repo_url, branch, commit_ref, description) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/,?/*$9*/)`,
		u.OrgID, nzID(in.ProjectID), taskID, u.ID, strings.TrimSpace(in.Title), in.RepoURL, in.Branch, in.CommitRef, in.Description).Scan(&id)
	if err != nil {
		return err
	}
	rows, _ := dbQuery(ctx, s.DB, `SELECT id FROM users WHERE org_id=?/*$1*/ AND role='supervisor' AND active`, u.OrgID)
	var ids []int64
	for rows.Next() {
		var x int64
		rows.Scan(&x)
		ids = append(ids, x)
	}
	rows.Close()
	for _, x := range ids {
		if x != u.ID {
			s.notify(ctx, x, fmt.Sprintf("سورس جدید برای بررسی از %s: %s", u.FullName, in.Title), "/reviews")
		}
	}
	writeJSON(w, 201, H{"id": id})
	return nil
}

func (s *Server) reviewDecide(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Status string `json:"status"`
		Score  int    `json:"score"`
		Note   string `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	if !contains([]string{"approved", "changes_requested", "rejected"}, in.Status) {
		return Bad("نتیجه بررسی معتبر نیست.")
	}
	var score any
	if in.Score >= 1 && in.Score <= 5 {
		score = in.Score
	}
	wh := &Where{}
	orgScope(wh, u, "org_id")
	wh.Add("id=?", id)
	var sub int64
	var title string
	args := append([]any{in.Status, score, in.Note, u.ID}, wh.Args...)
	where := shift(wh, 4)
	if err := dbUpdateReturning(r.Context(), s.DB,
		`UPDATE code_reviews SET status=?/*$1*/, score=?/*$2*/, review_note=?/*$3*/, reviewer_id=?/*$4*/, reviewed_at=now() WHERE `+where,
		`SELECT submitter_id, title FROM code_reviews WHERE `+where, args...).Scan(&sub, &title); err != nil {
		return ErrNotFound
	}
	if sub != 0 && sub != u.ID {
		s.notify(r.Context(), sub, fmt.Sprintf("نتیجه بررسی «%s»: %s", title, ReviewStatusLabels[in.Status]), "/reviews")
	}
	writeJSON(w, 200, H{"ok": true})
	return nil
}

// ---------- follow-ups / notices to management ----------
func (s *Server) followupList(w http.ResponseWriter, r *http.Request, u *User) error {
	wh := &Where{}
	orgScope(wh, u, "f.org_id")
	if !u.Is(SA) {
		wh.Add("(f.created_by=? OR f.assigned_to=?)", u.ID, u.ID)
	}
	wh.Add("NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=? AND d.kind='followup' AND d.message_id=f.id)", u.ID)
	if v := q(r, "status"); v != "" {
		wh.Add("f.status=?", v)
	}
	if v := q(r, "severity"); v != "" {
		wh.Add("f.severity=?", v)
	}
	sel := `f.id, f.title, f.body, f.severity, f.status, f.due_date, f.created_at, f.resolved_at, cb.full_name AS created_by_name, cb.role AS created_by_role,
		at.full_name AS assigned_name, at.role AS assigned_role, t.key AS task_key, t.title AS task_title,
		k.number AS ticket_number, k.subject AS ticket_subject, k.id AS ticket_id`
	base := `FROM followups f LEFT JOIN users cb ON cb.id=f.created_by LEFT JOIN users at ON at.id=f.assigned_to LEFT JOIN tasks t ON t.id=f.task_id LEFT JOIN tickets k ON k.id=f.ticket_id WHERE ` + wh.SQL()
	order := "CASE f.status WHEN 'open' THEN 0 WHEN 'in_progress' THEN 1 ELSE 2 END, FIELD(f.severity,'critical','high','normal','info'), f.created_at DESC"
	if wantsExcel(r) {
		items, err := s.list(r.Context(), "SELECT "+sel+" "+base+" ORDER BY "+order, wh.Args...)
		if err != nil {
			return err
		}
		if err := s.addFollowupNoteCounts(r.Context(), items, u.ID); err != nil {
			return err
		}
		rows := [][]any{}
		for _, m := range items {
			rows = append(rows, []any{m["title"], SeverityLabels[fmt.Sprint(m["severity"])], FollowupStatusLabels[fmt.Sprint(m["status"])], m["created_by_name"], m["assigned_name"], m["task_key"], m["ticket_number"], m["due_date"], m["created_at"], m["resolved_at"], m["notes"]})
		}
		return s.excel(w, r, u, "اطلاع‌رسانی‌ها و پیگیری‌ها", []Col{{"عنوان", 32}, {"اهمیت", 9}, {"وضعیت", 12}, {"گزارش‌دهنده", 16}, {"مسئول پیگیری", 16}, {"تسک", 10}, {"تیکت", 14}, {"مهلت", 11}, {"ایجاد", 16}, {"رسیدگی", 16}, {"یادداشت", 8}}, rows, nil, nil, "Followups")
	}
	res, err := s.page(r, sel, base, order, wh.Args, 25)
	if err != nil {
		return err
	}
	items := res["results"].([]map[string]any)
	if err := s.addFollowupNoteCounts(r.Context(), items, u.ID); err != nil {
		return err
	}
	for _, m := range items {
		m["status_label"] = FollowupStatusLabels[fmt.Sprint(m["status"])]
		m["severity_label"] = SeverityLabels[fmt.Sprint(m["severity"])]
		m["created_by_role"] = RoleLabels[fmt.Sprint(m["created_by_role"])]
		m["assigned_role"] = RoleLabels[fmt.Sprint(m["assigned_role"])]
	}
	writeJSON(w, 200, res)
	return nil
}

func (s *Server) addFollowupNoteCounts(ctx context.Context, items []map[string]any, userID int64) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, toInt64(item["id"]))
		item["notes"] = int64(0)
	}
	wh := &Where{}
	wh.Add("n.followup_id IN (?)", ids)
	wh.Add("NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=? AND d.kind='followup_note' AND d.message_id=n.id)", userID)
	counts, err := s.list(ctx, `SELECT n.followup_id, count(*) AS notes FROM followup_notes n WHERE `+wh.SQL()+` GROUP BY n.followup_id`, wh.Args...)
	if err != nil {
		return err
	}
	byID := make(map[int64]any, len(counts))
	for _, count := range counts {
		byID[toInt64(count["followup_id"])] = count["notes"]
	}
	for _, item := range items {
		if count, ok := byID[toInt64(item["id"])]; ok {
			item["notes"] = count
		}
	}
	return nil
}

func (s *Server) followupCreate(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Title      string `json:"title"`
		Body       string `json:"body"`
		Severity   string `json:"severity"`
		AssignedTo int64  `json:"assigned_to"`
		TaskKey    string `json:"task_key"`
		TicketID   int64  `json:"ticket_id"`
		DueDate    string `json:"due_date"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	errs := map[string]string{}
	if strings.TrimSpace(in.Title) == "" {
		errs["title"] = "عنوان لازم است."
	}
	if _, ok := SeverityLabels[in.Severity]; !ok {
		in.Severity = "normal"
	}
	due := optDate(in.DueDate, "due_date", errs)
	if len(errs) > 0 {
		return FieldErr(errs)
	}
	ctx := r.Context()
	if in.AssignedTo == 0 {
		dbQueryRow(ctx, s.DB, `SELECT id FROM users WHERE org_id=?/*$1*/ AND role='org_manager' AND active ORDER BY id LIMIT 1`, u.OrgID).Scan(&in.AssignedTo)
	}
	var taskID any
	if in.TaskKey != "" {
		if t, err := s.findTask(ctx, u, in.TaskKey); err == nil {
			taskID = t.ID
		}
	}
	var id int64
	err := dbQueryRow(ctx, s.DB, `INSERT INTO followups(org_id, title, body, severity, created_by, assigned_to, task_id, ticket_id, due_date) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/,?/*$9*/)`,
		u.OrgID, strings.TrimSpace(in.Title), in.Body, in.Severity, u.ID, nzID(in.AssignedTo), taskID, nzID(in.TicketID), due).Scan(&id)
	if err != nil {
		return err
	}
	if in.AssignedTo != 0 && in.AssignedTo != u.ID {
		s.notify(ctx, in.AssignedTo, fmt.Sprintf("اطلاع‌رسانی %s از %s: %s", SeverityLabels[in.Severity], u.FullName, in.Title), fmt.Sprintf("/followups?open=%d", id))
	}
	writeJSON(w, 201, H{"id": id})
	return nil
}

func (s *Server) followupGet(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	wh := &Where{}
	orgScope(wh, u, "f.org_id")
	if !u.Is(SA) {
		wh.Add("(f.created_by=? OR f.assigned_to=?)", u.ID, u.ID)
	}
	wh.Add("NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=? AND d.kind='followup' AND d.message_id=f.id)", u.ID)
	wh.Add("f.id=?", id)
	followup, err := s.one(r.Context(), `SELECT f.id, f.title, f.body, f.severity, f.status, f.due_date, f.created_at, f.resolved_at,
		f.created_by, f.assigned_to, f.task_id, f.ticket_id, cb.full_name AS created_by_name, cb.role AS created_by_role,
		at.full_name AS assigned_name, at.role AS assigned_role, t.key AS task_key, t.title AS task_title,
		k.number AS ticket_number, k.subject AS ticket_subject
		FROM followups f LEFT JOIN users cb ON cb.id=f.created_by LEFT JOIN users at ON at.id=f.assigned_to
		LEFT JOIN tasks t ON t.id=f.task_id LEFT JOIN tickets k ON k.id=f.ticket_id WHERE `+wh.SQL(), wh.Args...)
	if err != nil {
		return err
	}
	followup["status_label"] = FollowupStatusLabels[fmt.Sprint(followup["status"])]
	followup["severity_label"] = SeverityLabels[fmt.Sprint(followup["severity"])]
	followup["created_by_role"] = RoleLabels[fmt.Sprint(followup["created_by_role"])]
	followup["assigned_role"] = RoleLabels[fmt.Sprint(followup["assigned_role"])]
	notes, err := s.list(r.Context(), `SELECT n.id, n.body, n.created_at, u.full_name AS author, u.role AS author_role FROM followup_notes n
		LEFT JOIN users u ON u.id=n.author_id WHERE n.followup_id=?/*$1*/
		AND NOT EXISTS (SELECT 1 FROM user_message_dismissals d WHERE d.user_id=?/*$2*/ AND d.kind='followup_note' AND d.message_id=n.id)
		ORDER BY n.created_at`, id, u.ID)
	if err != nil {
		return err
	}
	_, _ = dbExec(r.Context(), s.DB, `UPDATE notifications SET read_at=now() WHERE user_id=?/*$1*/ AND read_at IS NULL AND link LIKE '/followups%'`, u.ID)
	for _, note := range notes {
		note["author_role"] = RoleLabels[fmt.Sprint(note["author_role"])]
	}
	writeJSON(w, 200, H{"followup": followup, "notes": notes})
	return nil
}

func (s *Server) followupNote(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Body   string `json:"body"`
		Status string `json:"status"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	in.Body = strings.TrimSpace(in.Body)
	in.Status = strings.TrimSpace(in.Status)
	if in.Status != "" {
		if _, ok := FollowupStatusLabels[in.Status]; !ok {
			return FieldErr(map[string]string{"status": "وضعیت پیگیری معتبر نیست."})
		}
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var creator, assigned *int64
	var org int64
	var title, currentStatus string
	err = dbQueryRow(ctx, tx, `SELECT org_id, created_by, assigned_to, title, status FROM followups WHERE id=?/*$1*/ FOR UPDATE`, id).Scan(&org, &creator, &assigned, &title, &currentStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if !u.Is(SA) && org != u.OrgID {
		return ErrNotFound
	}
	if !u.Is(SA) && !is(creator, u.ID) && !is(assigned, u.ID) {
		return ErrForbidden
	}
	statusChanged, err := followupStatusChanged(currentStatus, in.Status)
	if err != nil {
		return err
	}
	if in.Body == "" && !statusChanged {
		return FieldErr(map[string]string{"body": "شرح پاسخ یا تغییر وضعیت لازم است."})
	}

	if in.Body != "" {
		if _, err := dbExec(ctx, tx, `INSERT INTO followup_notes(followup_id, author_id, body) VALUES (?/*$1*/,?/*$2*/,?/*$3*/)`, id, u.ID, in.Body); err != nil {
			return err
		}
	}
	if statusChanged {
		if _, err := dbExec(ctx, tx, `UPDATE followups SET status=?/*$1*/, resolved_at=CASE WHEN ?/*$1*/='resolved' THEN now() ELSE NULL END WHERE id=?/*$2*/`, in.Status, id); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	link := fmt.Sprintf("/followups?open=%d", id)
	notice := fmt.Sprintf("پاسخ جدید در پیگیری «%s» از %s ثبت شد.", title, u.FullName)
	if statusChanged {
		notice = fmt.Sprintf("وضعیت پیگیری «%s» به «%s» تغییر کرد.", title, FollowupStatusLabels[in.Status])
		if in.Body != "" {
			notice += fmt.Sprintf(" پاسخ جدید از %s هم ثبت شد.", u.FullName)
		}
	}
	for _, recipient := range followupRecipients(creator, assigned, u.ID) {
		s.notify(ctx, recipient, notice, link)
	}
	writeJSON(w, 200, H{"ok": true})
	return nil
}

func followupStatusChanged(current, requested string) (bool, error) {
	if requested == "" {
		return false, nil
	}
	if _, ok := FollowupStatusLabels[requested]; !ok {
		return false, FieldErr(map[string]string{"status": "وضعیت پیگیری معتبر نیست."})
	}
	return current != requested, nil
}

func followupRecipients(creator, assigned *int64, actorID int64) []int64 {
	recipients := make([]int64, 0, 2)
	seen := make(map[int64]struct{}, 2)
	for _, participant := range []*int64{creator, assigned} {
		if participant == nil || *participant == actorID {
			continue
		}
		if _, ok := seen[*participant]; ok {
			continue
		}
		seen[*participant] = struct{}{}
		recipients = append(recipients, *participant)
	}
	return recipients
}
