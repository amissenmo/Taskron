package app

// Performance points: the only source of points is the task creator's 1-5 star
// rating, awarded once to whoever completed the task. Reports aggregate those
// points per person; the reward threshold is evaluated against the total.

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

func canScore(u *User) bool { return u.Is(SA, OM, PM, SV) }

func (s *Server) pointsList(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	can := canScore(u)
	orgID := u.OrgID
	if u.Is(SA) {
		if v := q(r, "org"); v != "" {
			orgID = int64(qInt(r, "org", 0))
		} else {
			orgID = 0
		}
	}
	wh := &Where{}
	if can {
		if orgID != 0 {
			wh.Add("p.org_id=?", orgID)
		}
		if v := q(r, "user"); v != "" {
			wh.Add("p.user_id=?", v)
		}
	} else {
		wh.Add("p.user_id=?", u.ID)
	}
	sel := `p.id, p.points, p.note, p.created_at, p.task_key, t.title AS task_title,
		x.full_name AS user, x.role, ab.full_name AS awarded_by`
	base := `FROM staff_points p JOIN users x ON x.id=p.user_id JOIN tasks t ON t.id=p.task_id AND t.status='done'
		AND (t.due_date IS NULL OR t.completed_at IS NULL OR DATE(t.completed_at) <= t.due_date)
		LEFT JOIN users ab ON ab.id=p.awarded_by WHERE ` + wh.SQL()
	res, err := s.page(r, sel, base, "p.created_at DESC", wh.Args, 20)
	if err != nil {
		return err
	}
	for _, m := range res["results"].([]map[string]any) {
		m["role_label"] = RoleLabels[fmt.Sprint(m["role"])]
	}

	threshold := s.rewardThreshold(ctx)
	summary := []map[string]any{}
	if can {
		summary, _ = s.list(ctx, `SELECT x.id, x.full_name AS name, x.role, un.name AS unit, o.name AS org,
			COALESCE(sum(p.points),0) AS points, count(p.id) AS entries,
			(SELECT count(*) FROM staff_rewards r WHERE r.user_id=x.id) AS rewards
			FROM users x LEFT JOIN units un ON un.id=x.unit_id LEFT JOIN organizations o ON o.id=x.org_id
			LEFT JOIN staff_points p ON p.user_id=x.id AND EXISTS (SELECT 1 FROM tasks t WHERE t.id=p.task_id AND t.status='done' AND (t.due_date IS NULL OR t.completed_at IS NULL OR DATE(t.completed_at) <= t.due_date))
			WHERE x.active AND x.role IN ('developer','support','supervisor','project_manager') AND (?/*$1*/=0 OR x.org_id=?/*$1*/)
			GROUP BY x.id, un.name, o.name ORDER BY points DESC, x.full_name`, orgID)
	} else {
		summary, _ = s.list(ctx, `SELECT x.id, x.full_name AS name, x.role, un.name AS unit, o.name AS org,
			COALESCE(sum(p.points),0) AS points, count(p.id) AS entries,
			(SELECT count(*) FROM staff_rewards r WHERE r.user_id=x.id) AS rewards
			FROM users x LEFT JOIN units un ON un.id=x.unit_id LEFT JOIN organizations o ON o.id=x.org_id
			LEFT JOIN staff_points p ON p.user_id=x.id AND EXISTS (SELECT 1 FROM tasks t WHERE t.id=p.task_id AND t.status='done' AND (t.due_date IS NULL OR t.completed_at IS NULL OR DATE(t.completed_at) <= t.due_date))
			WHERE x.id=?/*$1*/ GROUP BY x.id, un.name, o.name`, u.ID)
	}
	for _, m := range summary {
		m["role_label"] = RoleLabels[fmt.Sprint(m["role"])]
		m["eligible"] = toInt64(m["points"]) >= int64(threshold)
	}

	rewards := []map[string]any{}
	if can {
		rewards, _ = s.list(ctx, `SELECT r.id, r.title, r.amount, r.note, r.status, r.created_at, x.full_name AS user, cb.full_name AS created_by
			FROM staff_rewards r JOIN users x ON x.id=r.user_id LEFT JOIN users cb ON cb.id=r.created_by
			WHERE (?/*$1*/=0 OR r.org_id=?/*$1*/) ORDER BY r.created_at DESC LIMIT 60`, orgID)
	} else {
		rewards, _ = s.list(ctx, `SELECT r.id, r.title, r.amount, r.note, r.status, r.created_at, x.full_name AS user, cb.full_name AS created_by
			FROM staff_rewards r JOIN users x ON x.id=r.user_id LEFT JOIN users cb ON cb.id=r.created_by
			WHERE r.user_id=?/*$1*/ ORDER BY r.created_at DESC LIMIT 60`, u.ID)
	}
	var myTotal int64
	dbQueryRow(ctx, s.DB, `SELECT COALESCE(sum(p.points),0) FROM staff_points p JOIN tasks t ON t.id=p.task_id WHERE p.user_id=?/*$1*/ AND t.status='done' AND (t.due_date IS NULL OR t.completed_at IS NULL OR DATE(t.completed_at) <= t.due_date)`, u.ID).Scan(&myTotal)

	res["can_award"] = can
	res["can_report"] = can // managers including supervisors see everyone's performance
	res["threshold"] = threshold
	res["my_total"] = myTotal
	res["summary"] = summary
	res["rewards"] = rewards
	writeJSON(w, 200, res)
	return nil
}

// awardTaskRating is the only scoring path left in the platform.
// The task creator's 1-5 star rating is granted to the person who completed the task,
// exactly once, when the task first reaches "done".
func (s *Server) awardTaskRating(ctx context.Context, r *http.Request, t *taskRow, completerID int64) error {
	var rating, orgID int
	var creatorID *int64
	var overdue bool
	if err := dbQueryRow(ctx, s.DB, `SELECT t.rating, t.org_id, t.creator_id,
		(COALESCE(t.due_date, pt.due_date) IS NOT NULL AND COALESCE(t.due_date, pt.due_date) < CURRENT_DATE) AS overdue
		FROM tasks t LEFT JOIN tasks pt ON pt.id=t.parent_id WHERE t.id=?/*$1*/`, t.ID).Scan(&rating, &orgID, &creatorID, &overdue); err != nil {
		return err
	}
	if rating < 1 || rating > 5 || completerID == 0 {
		return nil
	}
	if overdue {
		s.notify(ctx, completerID, fmt.Sprintf("تسک %s پس از پایان ددلاین تکمیل شد و امتیازی برای آن ثبت نشد.", t.Key), "/tasks/"+t.Key)
		s.audit(r, nil, "task", "عدم امتیازدهی (تأخیر ددلاین)", "task", t.Key, "ددلاین گذشته است")
		return nil
	}
	// The flag makes this idempotent even if the task is reopened and closed again.
	ct, err := dbExec(ctx, s.DB, `UPDATE tasks SET points_awarded=TRUE WHERE id=?/*$1*/ AND NOT points_awarded`, t.ID)
	if err != nil {
		return err
	}
	affected, err := ct.RowsAffected()
	if err != nil || affected == 0 {
		return err
	}
	var role, name string
	var targetOrg *int64
	if err := dbQueryRow(ctx, s.DB, `SELECT role, org_id, full_name FROM users WHERE id=?/*$1*/ AND active`, completerID).Scan(&role, &targetOrg, &name); err != nil {
		return nil
	}
	if role == CUS || role == SA {
		return nil
	}
	note := fmt.Sprintf("امتیاز %d ستاره تسک %s (تعیین‌شده توسط ایجادکننده)", rating, t.Key)
	if _, err := dbExec(ctx, s.DB, `INSERT INTO staff_points(org_id, user_id, task_id, task_key, points, note, awarded_by)
		VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/)`, orgID, completerID, t.ID, t.Key, rating, note, creatorID); err != nil {
		return err
	}
	s.notify(ctx, completerID, fmt.Sprintf("برای تکمیل تسک %s، %d امتیاز عملکرد دریافت کردید", t.Key, rating), "/points")
	s.audit(r, nil, "task", "امتیازدهی تسک", "task", t.Key, fmt.Sprintf("%d امتیاز به %s", rating, name))
	return nil
}

// awardPoints/pointsAward/taskPoints/rewardCreate remain for backward compatibility
// with old API clients, but no screen in the platform exposes manual scoring any more.
func (s *Server) awardPoints(ctx context.Context, r *http.Request, u *User, taskID any, taskKey string, orgID, target int64, points int, note string) (int64, error) {
	if points < 1 || points > 100 {
		return 0, FieldErr(map[string]string{"points": "امتیاز بین ۱ تا ۱۰۰ است."})
	}
	if target == 0 {
		return 0, FieldErr(map[string]string{"user_id": "کارشناس دریافت‌کننده امتیاز را انتخاب کنید."})
	}
	var role string
	var targetOrg *int64
	if err := dbQueryRow(ctx, s.DB, `SELECT role, org_id FROM users WHERE id=?/*$1*/ AND active`, target).Scan(&role, &targetOrg); err != nil {
		return 0, FieldErr(map[string]string{"user_id": "کاربر یافت نشد."})
	}
	if role == CUS || role == SA {
		return 0, FieldErr(map[string]string{"user_id": "امتیاز فقط برای کارشناسان و کارکنان ثبت می‌شود."})
	}
	if !u.Is(SA) && !is(targetOrg, u.OrgID) {
		return 0, ErrForbidden
	}
	if orgID == 0 {
		orgID = u.OrgID
	}
	if _, err := dbExec(ctx, s.DB, `INSERT INTO staff_points(org_id, user_id, task_id, task_key, points, note, awarded_by)
		VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/)`, orgID, target, taskID, strings.TrimSpace(taskKey), points, strings.TrimSpace(note), u.ID); err != nil {
		return 0, err
	}
	msg := fmt.Sprintf("%s بابت %s به شما %d امتیاز داد", u.FullName, map[bool]string{true: "تسک " + taskKey, false: "عملکرد شما"}[taskKey != ""], points)
	s.notify(ctx, target, msg, "/points")
	if taskKey != "" {
		s.audit(r, u, "task", "امتیازدهی تسک", "task", taskKey, fmt.Sprintf("%d امتیاز", points))
	} else {
		s.audit(r, u, "user", "ثبت امتیاز کارشناس", "user", fmt.Sprint(target), fmt.Sprintf("%d امتیاز", points))
	}
	var total int64
	dbQueryRow(ctx, s.DB, `SELECT COALESCE(sum(points),0) FROM staff_points WHERE user_id=?/*$1*/`, target).Scan(&total)
	return total, nil
}

func (s *Server) pointsAward(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		TaskKey string `json:"task_key"`
		UserID  int64  `json:"user_id"`
		Points  int    `json:"points"`
		Note    string `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	var taskID any
	var taskKey string
	org := u.OrgID
	target := in.UserID
	if strings.TrimSpace(in.TaskKey) != "" {
		t, err := s.findTask(ctx, u, strings.TrimSpace(in.TaskKey))
		if err != nil {
			return err
		}
		taskID, taskKey, org = t.ID, t.Key, t.OrgID
		if t.AssigneeID != nil {
			target = *t.AssigneeID
		}
	}
	total, err := s.awardPoints(ctx, r, u, taskID, taskKey, org, target, in.Points, in.Note)
	if err != nil {
		return err
	}
	writeJSON(w, 201, H{"ok": true, "total": total, "detail": "امتیاز ثبت شد."})
	return nil
}

func (s *Server) taskPoints(w http.ResponseWriter, r *http.Request, u *User) error {
	t, err := s.findTask(r.Context(), u, chi.URLParam(r, "key"))
	if err != nil {
		return err
	}
	var in struct {
		UserID int64  `json:"user_id"`
		Points int    `json:"points"`
		Note   string `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	target := in.UserID
	if target == 0 && t.AssigneeID != nil {
		target = *t.AssigneeID
	}
	if target == 0 {
		return Bad("برای این تسک مسئولی تعیین نشده است؛ ابتدا آن را ارجاع دهید.")
	}
	total, err := s.awardPoints(r.Context(), r, u, t.ID, t.Key, t.OrgID, target, in.Points, in.Note)
	if err != nil {
		return err
	}
	writeJSON(w, 201, H{"ok": true, "total": total, "detail": "امتیاز ثبت شد."})
	return nil
}

func (s *Server) rewardCreate(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		UserID int64  `json:"user_id"`
		Title  string `json:"title"`
		Amount int64  `json:"amount"`
		Note   string `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	errs := map[string]string{}
	if strings.TrimSpace(in.Title) == "" {
		errs["title"] = "عنوان پاداش لازم است."
	}
	if in.Amount < 0 {
		errs["amount"] = "مبلغ نمی‌تواند منفی باشد."
	}
	if in.UserID == 0 {
		errs["user_id"] = "کارشناس را انتخاب کنید."
	}
	if len(errs) > 0 {
		return FieldErr(errs)
	}
	var role string
	var targetOrg *int64
	if err := dbQueryRow(ctx, s.DB, `SELECT role, org_id FROM users WHERE id=?/*$1*/ AND active`, in.UserID).Scan(&role, &targetOrg); err != nil {
		return FieldErr(map[string]string{"user_id": "کاربر یافت نشد."})
	}
	if role == CUS || role == SA {
		return FieldErr(map[string]string{"user_id": "پاداش فقط برای کارکنان سازمان است."})
	}
	if !u.Is(SA) && !is(targetOrg, u.OrgID) {
		return ErrForbidden
	}
	var total int64
	dbQueryRow(ctx, s.DB, `SELECT COALESCE(sum(points),0) FROM staff_points WHERE user_id=?/*$1*/`, in.UserID).Scan(&total)
	threshold := s.rewardThreshold(ctx)
	if total < int64(threshold) {
		return Bad(fmt.Sprintf("امتیاز این کارشناس %d است؛ برای ثبت پاداش باید حداقل %d امتیاز داشته باشد.", total, threshold))
	}
	org := u.OrgID
	if targetOrg != nil {
		org = *targetOrg
	}
	var id int64
	if err := dbQueryRow(ctx, s.DB, `INSERT INTO staff_rewards(org_id, user_id, title, amount, note, created_by)
		VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/)`, org, in.UserID, strings.TrimSpace(in.Title), in.Amount, strings.TrimSpace(in.Note), u.ID).Scan(&id); err != nil {
		return err
	}
	s.notify(ctx, in.UserID, fmt.Sprintf("پاداش «%s» برای شما ثبت شد", strings.TrimSpace(in.Title)), "/points")
	s.audit(r, u, "user", "ثبت پاداش", "user", fmt.Sprint(in.UserID), in.Title)
	writeJSON(w, 201, H{"id": id, "detail": "پاداش ثبت شد."})
	return nil
}
