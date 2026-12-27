package app

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type claims struct {
	UID  int64  `json:"uid"`
	Kind string `json:"kind"` // access | refresh
	jwt.RegisteredClaims
}

func (s *Server) issue(uid int64, kind string, ttl time.Duration) (string, error) {
	c := claims{UID: uid, Kind: kind, RegisteredClaims: jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)), IssuedAt: jwt.NewNumericDate(time.Now()), Issuer: "crm"}}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.Cfg.JWTSecret)
}

func (s *Server) parse(tok, kind string) (int64, error) {
	c := &claims{}
	t, err := jwt.ParseWithClaims(tok, c, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("bad alg")
		}
		return s.Cfg.JWTSecret, nil
	})
	if err != nil || !t.Valid || c.Kind != kind {
		return 0, Err(401, "نشست شما منقضی شده است. دوباره وارد شوید.")
	}
	return c.UID, nil
}

// --- tiny in-process cache of authenticated users (5s) keeps the hot path off the DB ---
type cachedUser struct {
	u   *User
	exp time.Time
}

var userCache sync.Map

func (s *Server) loadUser(ctx context.Context, id int64) (*User, error) {
	if v, ok := userCache.Load(id); ok {
		cu := v.(cachedUser)
		if time.Now().Before(cu.exp) {
			return cu.u, nil
		}
	}
	u := &User{}
	var active bool
	var org, unit *int64
	err := dbQueryRow(ctx, s.DB, `SELECT id, org_id, unit_id, username, full_name, role, active FROM users WHERE id=?/*$1*/`, id).
		Scan(&u.ID, &org, &unit, &u.Username, &u.FullName, &u.Role, &active)
	if err != nil || !active {
		return nil, Err(401, "حساب کاربری شما غیرفعال است یا وجود ندارد.")
	}
	if org != nil {
		u.OrgID = *org
	}
	if unit != nil {
		u.UnitID = *unit
	}
	userCache.Store(id, cachedUser{u, time.Now().Add(5 * time.Second)})
	return u, nil
}

func forgetUser(id int64) { userCache.Delete(id) }

func (s *Server) authenticate(r *http.Request) (*User, error) {
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return nil, Err(401, "برای دسترسی باید وارد سامانه شوید.")
	}
	uid, err := s.parse(strings.TrimPrefix(h, "Bearer "), "access")
	if err != nil {
		return nil, err
	}
	return s.loadUser(r.Context(), uid)
}

// --- per-IP login throttle (in addition to per-account lockout) ---
var ipHits sync.Map

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password-1"), 10)

func ipThrottled(ip string) bool {
	now := time.Now()
	v, _ := ipHits.LoadOrStore(ip, &[]time.Time{})
	list := v.(*[]time.Time)
	var keep []time.Time
	for _, t := range *list {
		if now.Sub(t) < time.Minute {
			keep = append(keep, t)
		}
	}
	keep = append(keep, now)
	*list = keep
	return len(keep) > 20
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
		TotpCode string `json:"totp_code"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	in.Username = strings.ToLower(strings.TrimSpace(EnDigits(in.Username)))
	if in.Username == "" || in.Password == "" {
		return Bad("نام کاربری و رمز عبور را وارد کنید.")
	}
	if ipThrottled(clientIP(r)) {
		return Err(429, "تعداد درخواست‌های ورود زیاد است. یک دقیقه بعد دوباره تلاش کنید.")
	}
	var id int64
	var hash, role string
	var active bool
	var fails int
	var locked *time.Time
	err := dbQueryRow(r.Context(), s.DB, `SELECT id, password_hash, role, active, failed_logins, locked_until FROM users WHERE username=?/*$1*/`, in.Username).
		Scan(&id, &hash, &role, &active, &fails, &locked)
	fail := func(msg string) error {
		s.audit(r, nil, "auth", "ورود ناموفق", "user", in.Username, msg)
		return Bad(msg)
	}
	if err != nil {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(in.Password)) // same timing as a real check
		return fail("نام کاربری یا رمز عبور نادرست است.")
	}
	if locked != nil && locked.After(time.Now()) {
		return Err(429, fmt.Sprintf("به دلیل تلاش‌های ناموفق، حساب تا %d دقیقه قفل است.", s.Cfg.LockMinutes))
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		fails++
		if fails >= s.Cfg.MaxLoginFails {
			dbExec(r.Context(), s.DB, `UPDATE users SET failed_logins=0, locked_until=DATE_ADD(NOW(), INTERVAL ?/*$2*/ MINUTE) WHERE id=?/*$1*/`, id, s.Cfg.LockMinutes)
			return fail(fmt.Sprintf("رمز نادرست است. حساب به مدت %d دقیقه قفل شد.", s.Cfg.LockMinutes))
		}
		dbExec(r.Context(), s.DB, `UPDATE users SET failed_logins=?/*$2*/ WHERE id=?/*$1*/`, id, fails)
		msg := "نام کاربری یا رمز عبور نادرست است."
		if left := s.Cfg.MaxLoginFails - fails; left < 3 {
			msg += fmt.Sprintf(" (%d تلاش باقی‌مانده)", left)
		}
		return fail(msg)
	}
	if !active {
		return fail("حساب کاربری شما غیرفعال است. با مدیر سازمان تماس بگیرید.")
	}
	if _, totpEnabled, _, _ := s.getTOTPRecord(r.Context(), id); totpEnabled {
		if strings.TrimSpace(in.TotpCode) == "" {
			writeJSON(w, 200, H{"require_2fa": true, "detail": "کد ۶ رقمی تایید دومرحله‌ای (یا کد بازیابی) را وارد کنید."})
			return nil
		}
		ok, _, _ := s.verifyUserTOTPOrRecovery(r.Context(), id, in.TotpCode)
		if !ok {
			return fail("کد تایید دومرحله‌ای نادرست یا منقضی شده است.")
		}
	}
	dbExec(r.Context(), s.DB, `UPDATE users SET failed_logins=0, locked_until=NULL, last_login=now() WHERE id=?/*$1*/`, id)
	forgetUser(id)
	u, err := s.loadUser(r.Context(), id)
	if err != nil {
		return err
	}
	access, _ := s.issue(id, "access", s.Cfg.AccessTTL)
	refresh, _ := s.issue(id, "refresh", s.Cfg.RefreshTTL)
	s.audit(r, u, "auth", "ورود", "user", u.Username, "")
	me, err := s.meData(r.Context(), u)
	if err != nil {
		return err
	}
	writeJSON(w, 200, H{"access": access, "refresh": refresh, "user": me})
	return nil
}

func (s *Server) refresh(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Refresh string }
	if err := decode(r, &in); err != nil {
		return err
	}
	uid, err := s.parse(in.Refresh, "refresh")
	if err != nil {
		return err
	}
	if _, err := s.loadUser(r.Context(), uid); err != nil {
		return err
	}
	access, _ := s.issue(uid, "access", s.Cfg.AccessTTL)
	refresh, _ := s.issue(uid, "refresh", s.Cfg.RefreshTTL)
	writeJSON(w, 200, H{"access": access, "refresh": refresh})
	return nil
}

func (s *Server) meData(ctx context.Context, u *User) (H, error) {
	m, err := s.one(ctx, `SELECT u.id, u.username, u.full_name AS name, u.email, u.phone, u.role, u.job_title, u.company,
		u.org_id, o.name AS org, u.unit_id, un.name AS unit, u.last_login
		FROM users u LEFT JOIN organizations o ON o.id=u.org_id LEFT JOIN units un ON un.id=u.unit_id WHERE u.id=?/*$1*/`, u.ID)
	if err != nil {
		return nil, err
	}
	m["role_label"] = RoleLabels[u.Role]
	m["perms"] = Perms(u.Role)
	return H(m), nil
}

func (s *Server) me(w http.ResponseWriter, r *http.Request, u *User) error {
	m, err := s.meData(r.Context(), u)
	if err != nil {
		return err
	}
	writeJSON(w, 200, m)
	return nil
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, u *User) error {
	s.audit(r, u, "auth", "خروج", "user", u.Username, "")
	writeJSON(w, 200, H{"ok": true})
	return nil
}

func validPassword(p string) string {
	if len([]rune(p)) < 12 {
		return "رمز عبور باید حداقل ۱۲ کاراکتر باشد."
	}
	hasL, hasD := false, false
	for _, c := range p {
		if c >= '0' && c <= '9' {
			hasD = true
		} else {
			hasL = true
		}
	}
	if !hasL || !hasD {
		return "رمز عبور باید ترکیبی از حرف و عدد باشد."
	}
	return ""
}

func hashPassword(p string) string {
	b, _ := bcrypt.GenerateFromPassword([]byte(p), 10)
	return string(b)
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Old  string `json:"old_password"`
		New1 string `json:"new_password1"`
		New2 string `json:"new_password2"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	var hash string
	dbQueryRow(r.Context(), s.DB, `SELECT password_hash FROM users WHERE id=?/*$1*/`, u.ID).Scan(&hash)
	errs := map[string]string{}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Old)) != nil {
		errs["old_password"] = "رمز فعلی نادرست است."
	}
	if m := validPassword(in.New1); m != "" {
		errs["new_password1"] = m
	}
	if in.New1 != in.New2 {
		errs["new_password2"] = "تکرار رمز با رمز جدید یکسان نیست."
	}
	if len(errs) > 0 {
		return FieldErr(errs)
	}
	_, err := dbExec(r.Context(), s.DB, `UPDATE users SET password_hash=?/*$2*/ WHERE id=?/*$1*/`, u.ID, hashPassword(in.New1))
	if err != nil {
		return err
	}
	writeJSON(w, 200, H{"ok": true, "detail": "رمز عبور با موفقیت تغییر کرد."})
	return nil
}

func (s *Server) meta(w http.ResponseWriter, r *http.Request, u *User) error {
	writeJSON(w, 200, H{
		"company":           s.Cfg.CompanyName,
		"today":             JDate(time.Now()),
		"roles":             choices(RoleLabels, RoleOrder),
		"task_statuses":     choices(TaskStatusLabels, TaskStatuses),
		"priorities":        choices(PriorityLabels, []string{"low", "medium", "high", "critical"}),
		"task_types":        choices(TaskTypeLabels, []string{"task", "bug", "feature", "request", "support", "improvement"}),
		"ticket_statuses":   choices(TicketStatusLabels, []string{"open", "in_progress", "waiting_customer", "answered", "closed"}),
		"unit_kinds":        choices(UnitKinds, []string{"dev", "support", "ops", "qa", "other"}),
		"letter_statuses":   choices(LetterStatusLabels, []string{"submitted", "under_review", "approved", "rejected", "returned"}),
		"letter_kinds":      choices(LetterKinds, []string{"internal", "request", "report", "contract"}),
		"review_statuses":   choices(ReviewStatusLabels, []string{"pending", "approved", "changes_requested", "rejected"}),
		"followup_statuses": choices(FollowupStatusLabels, []string{"open", "in_progress", "resolved"}),
		"severities":        choices(SeverityLabels, []string{"info", "normal", "high", "critical"}),
		"payment_statuses":  choices(PaymentStatusLabels, []string{"pending", "confirmed", "rejected"}),
		"payment_methods":   choices(PaymentMethods, []string{"transfer", "card", "cheque", "cash", "online"}),
		"project_statuses":  choices(ProjectStatusLabels, []string{"active", "on_hold", "done", "archived"}),
		"audit_categories":  choices(AuditCategories, []string{"auth", "user", "task", "ticket", "project", "review", "finance", "agent", "export", "system"}),
		"worker_moves":      WorkerMoves,
		"agent_llm":         s.llm().Key != "",
	})
	return nil
}

// ---------- audit & notifications ----------
func (s *Server) audit(r *http.Request, u *User, category, action, entity, entityID, detail string) {
	if flag, ok := r.Context().Value(auditedKey).(*bool); ok && flag != nil {
		*flag = true
	}
	var uid, org any
	uname, role := "", ""
	if u != nil {
		uid, uname, role = u.ID, u.Username, u.Role
		if u.OrgID != 0 {
			org = u.OrgID
		}
	}
	ua := r.UserAgent()
	if len(ua) > 200 {
		ua = ua[:200]
	}
	_, err := dbExec(context.WithoutCancel(r.Context()), s.DB, `INSERT INTO audit_logs(user_id, username, role, org_id, action, category, entity, entity_id, detail, ip, user_agent, method, path)
		VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/,?/*$9*/,?/*$10*/,?/*$11*/,?/*$12*/,?/*$13*/)`,
		uid, uname, role, org, action, category, entity, entityID, truncate(detail, 500), clientIP(r), ua, r.Method, r.URL.Path)
	if err != nil {
		logger.Error("audit insert", "err", err)
	}
}

var groupCategory = map[string]string{"auth": "auth", "users": "user", "orgs": "user", "tasks": "task", "tickets": "ticket", "mail": "ticket",
	"projects": "project", "letters": "review", "reviews": "review", "followups": "review", "finance": "finance",
	"satisfaction": "finance", "agent": "agent", "reports": "export", "system": "system", "notifications": "system", "points": "user"}

func (s *Server) auditReq(r *http.Request, u *User, group, title string, status int) {
	if group == "notifications" {
		return
	}
	cat := groupCategory[group]
	if cat == "" {
		cat = "system"
	}
	detail := ""
	if u != nil && u.Is(SA) {
		if raw := strings.TrimSpace(r.Header.Get("X-Inbox-For")); raw != "" {
			if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 && id != u.ID {
				var name, username string
				if dbQueryRow(r.Context(), s.DB, `SELECT full_name, username FROM users WHERE id=?/*$1*/`, id).Scan(&name, &username) == nil {
					detail = fmt.Sprintf("از کارتابل %s (%s)", name, username)
				}
			}
		}
	}
	s.audit(r, u, cat, title, group, "", detail)
}

func (s *Server) notify(ctx context.Context, userID int64, text, link string) {
	if userID == 0 {
		return
	}
	t := truncate(text, 250)
	var exists int
	bg := context.WithoutCancel(ctx)
	if dbQueryRow(bg, s.DB, `SELECT count(*) FROM notifications WHERE user_id=?/*$1*/ AND text=?/*$2*/ AND link=?/*$3*/ AND read_at IS NULL AND created_at > DATE_SUB(now(), INTERVAL 60 SECOND)`, userID, t, link).Scan(&exists) == nil && exists > 0 {
		return
	}
	dbExec(bg, s.DB, `INSERT INTO notifications(user_id, text, link) VALUES (?/*$1*/,?/*$2*/,?/*$3*/)`, userID, t, link)
}

// notifyAll creates an in-app notification for every active user. Users listed
// in linkFor receive a deep link (for example the letter they are party to),
// everybody else gets the fallback link.
func (s *Server) notifyAll(ctx context.Context, text, fallbackLink string, linkFor map[int64]string) {
	ctx = context.WithoutCancel(ctx)
	rows, err := dbQuery(ctx, s.DB, `SELECT id FROM users WHERE active`)
	if err != nil {
		logger.Warn("notify all failed", "err", err)
		return
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	for _, id := range ids {
		link := fallbackLink
		if l, ok := linkFor[id]; ok && l != "" {
			link = l
		}
		dbExec(ctx, s.DB, `INSERT INTO notifications(user_id, text, link) VALUES (?/*$1*/,?/*$2*/,?/*$3*/)`, id, truncate(text, 250), link)
	}
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
