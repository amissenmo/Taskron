package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// flexibleInt accepts JSON numbers (including floats), numeric strings, or empty/null values.
type flexibleInt int

func parseFlexibleInt64(b []byte) (int64, error) {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" {
		return 0, nil
	}
	if strings.HasPrefix(s, `"`) && strings.HasSuffix(s, `"`) {
		unq, err := strconv.Unquote(s)
		if err != nil {
			return 0, err
		}
		unq = strings.TrimSpace(EnDigits(unq))
		if unq == "" || strings.EqualFold(unq, "null") || strings.EqualFold(unq, "undefined") {
			return 0, nil
		}
		if idx := strings.IndexAny(unq, ".eE"); idx != -1 {
			unq = unq[:idx]
		}
		if unq == "" {
			return 0, nil
		}
		return strconv.ParseInt(unq, 10, 64)
	}
	var n int64
	if err := json.Unmarshal(b, &n); err == nil {
		return n, nil
	}
	var f float64
	if err := json.Unmarshal(b, &f); err == nil {
		return int64(f), nil
	}
	return 0, fmt.Errorf("invalid integer")
}

func (f *flexibleInt) UnmarshalJSON(b []byte) error {
	n, err := parseFlexibleInt64(b)
	if err != nil {
		return err
	}
	*f = flexibleInt(n)
	return nil
}

type flexibleInt64 int64

func (f *flexibleInt64) UnmarshalJSON(b []byte) error {
	n, err := parseFlexibleInt64(b)
	if err != nil {
		return err
	}
	*f = flexibleInt64(n)
	return nil
}

type flexibleBool struct {
	Valid bool
	Value bool
}

func (f *flexibleBool) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" {
		f.Valid = false
		return nil
	}
	var bv bool
	if err := json.Unmarshal(b, &bv); err == nil {
		f.Valid = true
		f.Value = bv
		return nil
	}
	var iv int
	if err := json.Unmarshal(b, &iv); err == nil {
		f.Valid = true
		f.Value = iv != 0
		return nil
	}
	var sv string
	if err := json.Unmarshal(b, &sv); err == nil {
		sv = strings.ToLower(strings.TrimSpace(EnDigits(sv)))
		if sv == "" || sv == "null" || sv == "undefined" {
			f.Valid = false
			return nil
		}
		f.Valid = true
		f.Value = sv == "1" || sv == "true" || sv == "yes" || sv == "on"
		return nil
	}
	return fmt.Errorf("invalid bool")
}

// ---------- organizations (super admin) ----------
func (s *Server) orgList(w http.ResponseWriter, r *http.Request, u *User) error {
	items, err := s.list(r.Context(), `SELECT o.id, o.name, o.seat_limit, o.active, o.created_at,
		(SELECT count(*) FROM users x WHERE x.org_id=o.id AND x.active AND x.role<>'customer') AS staff,
		(SELECT count(*) FROM users x WHERE x.org_id=o.id AND x.active AND x.role='customer') AS customers,
		(SELECT count(*) FROM projects p WHERE p.org_id=o.id) AS projects,
		(SELECT count(*) FROM tasks t WHERE t.org_id=o.id AND t.status NOT IN ('done','rejected')) AS open_tasks
		FROM organizations o ORDER BY o.name`)
	if err != nil {
		return err
	}
	if wantsExcel(r) {
		rows := [][]any{}
		for _, m := range items {
			rows = append(rows, []any{m["name"], m["seat_limit"], m["staff"], m["customers"], m["projects"], m["open_tasks"], yesNo(m["active"])})
		}
		return s.excel(w, r, u, "فهرست سازمان‌ها", []Col{{"سازمان", 28}, {"سقف کاربران", 13}, {"کارکنان فعال", 13}, {"مشتریان", 11}, {"پروژه‌ها", 10}, {"تسک باز", 10}, {"فعال", 8}}, rows, nil, nil, "Organizations")
	}
	writeJSON(w, 200, items)
	return nil
}

func (s *Server) orgSave(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Name      string       `json:"name"`
		SeatLimit flexibleInt  `json:"seat_limit"`
		Active    flexibleBool `json:"active"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	in.Name = strings.TrimSpace(in.Name)
	seatLimit := int(in.SeatLimit)
	if in.Name == "" || seatLimit < 1 {
		return FieldErr(map[string]string{"name": "نام و سقف کاربران (حداقل ۱) لازم است."})
	}
	active := !in.Active.Valid || in.Active.Value
	if r.Method == http.MethodPost {
		res, err := dbExec(r.Context(), s.DB, `INSERT INTO organizations(name, seat_limit, active) VALUES (?/*$1*/,?/*$2*/,?/*$3*/)`, in.Name, seatLimit, active)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		writeJSON(w, 201, H{"id": id, "ok": true})
		return nil
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var used int
	if err := dbQueryRow(r.Context(), s.DB, `SELECT count(*) FROM users WHERE org_id=?/*$1*/ AND active AND role<>'customer'`, id).Scan(&used); err != nil {
		return err
	}
	if seatLimit < used {
		return FieldErr(map[string]string{"seat_limit": fmt.Sprintf("این سازمان %d کاربر فعال دارد؛ سقف نمی‌تواند کمتر باشد.", used)})
	}
	if _, err := dbExec(r.Context(), s.DB, `UPDATE organizations SET name=?/*$2*/, seat_limit=?/*$3*/, active=?/*$4*/ WHERE id=?/*$1*/`, id, in.Name, seatLimit, active); err != nil {
		return err
	}
	writeJSON(w, 200, H{"ok": true})
	return nil
}

// orgDelete removes an organization. It is refused while the organization still
// holds active staff or open work, so nothing is silently lost.
func (s *Server) orgDelete(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	ctx := r.Context()
	var name string
	if err := dbQueryRow(ctx, s.DB, `SELECT name FROM organizations WHERE id=?/*$1*/`, id).Scan(&name); err != nil {
		return ErrNotFound
	}
	var totalOrgs int
	if err := dbQueryRow(ctx, s.DB, `SELECT count(*) FROM organizations`).Scan(&totalOrgs); err != nil {
		return err
	}
	if totalOrgs <= 1 {
		return FieldErr(map[string]string{"id": "تنها سازمان باقی‌مانده قابل حذف نیست."})
	}
	var staff, openTasks, units int
	if err := dbQueryRow(ctx, s.DB, `SELECT
		(SELECT count(*) FROM users WHERE org_id=?/*$1*/ AND active AND role<>'customer'),
		(SELECT count(*) FROM tasks WHERE org_id=?/*$1*/ AND status NOT IN ('done','rejected')),
		(SELECT count(*) FROM units WHERE org_id=?/*$1*/)`, id).Scan(&staff, &openTasks, &units); err != nil {
		return err
	}
	if staff > 0 || openTasks > 0 || units > 0 {
		parts := []string{}
		if staff > 0 {
			parts = append(parts, fmt.Sprintf("%d کاربر فعال", staff))
		}
		if openTasks > 0 {
			parts = append(parts, fmt.Sprintf("%d تسک باز", openTasks))
		}
		if units > 0 {
			parts = append(parts, fmt.Sprintf("%d واحد", units))
		}
		return FieldErr(map[string]string{"id": fmt.Sprintf("این سازمان قابل حذف نیست (%s). ابتدا آن‌ها را حذف یا غیرفعال کنید.", strings.Join(parts, "، "))})
	}
	if _, err := dbExec(ctx, s.DB, `DELETE FROM organizations WHERE id=?/*$1*/`, id); err != nil {
		return err
	}
	s.audit(r, u, "system", "حذف سازمان", "organization", fmt.Sprint(id), name)
	writeJSON(w, 200, H{"ok": true, "detail": "سازمان «" + name + "» حذف شد."})
	return nil
}

// ---------- units ----------
func (s *Server) unitList(w http.ResponseWriter, r *http.Request, u *User) error {
	wh := &Where{}
	if !u.Is(SA) {
		wh.Add("un.org_id=?", u.OrgID)
	} else if o := strings.TrimSpace(EnDigits(q(r, "org"))); o != "" && o != "0" && o != "all" {
		wh.Add("un.org_id=?", o)
	}
	items, err := s.list(r.Context(), `SELECT un.id, un.name, un.kind, un.seat_limit, un.org_id, o.name AS org,
		(SELECT count(*) FROM users x WHERE x.unit_id=un.id AND x.active) AS active,
		(SELECT GROUP_CONCAT(x.full_name SEPARATOR '، ') FROM users x WHERE x.unit_id=un.id AND x.active AND x.role='supervisor') AS supervisors
		FROM units un JOIN organizations o ON o.id=un.org_id WHERE `+wh.SQL()+` ORDER BY o.name, un.name`, wh.Args...)
	if err != nil {
		return err
	}
	for _, m := range items {
		kind := fmt.Sprint(m["kind"])
		if label, ok := UnitKinds[kind]; ok && label != "" {
			m["kind_label"] = label
		} else {
			m["kind_label"] = kind
		}
	}
	if wantsExcel(r) {
		rows := [][]any{}
		for _, m := range items {
			rows = append(rows, []any{m["org"], m["name"], m["kind_label"], m["seat_limit"], m["active"], m["supervisors"]})
		}
		return s.excel(w, r, u, "واحدها و ظرفیت", []Col{{"سازمان", 22}, {"واحد", 24}, {"نوع", 14}, {"سقف", 8}, {"فعال", 8}, {"ناظر", 26}}, rows, nil, nil, "Units")
	}
	writeJSON(w, 200, items)
	return nil
}

func (s *Server) unitSave(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Name      string        `json:"name"`
		Kind      string        `json:"kind"`
		SeatLimit flexibleInt   `json:"seat_limit"`
		OrgID     flexibleInt64 `json:"org_id"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	orgID := int64(in.OrgID)
	seatLimit := int(in.SeatLimit)
	if !u.Is(SA) {
		orgID = u.OrgID
	}
	in.Kind = strings.TrimSpace(in.Kind)
	if in.Kind == "" {
		in.Kind = "dev"
	}
	errs := map[string]string{}
	if strings.TrimSpace(in.Name) == "" {
		errs["name"] = "نام واحد لازم است."
	}
	if seatLimit < 1 {
		errs["seat_limit"] = "سقف باید حداقل ۱ باشد."
	}
	if orgID == 0 {
		errs["org_id"] = "سازمان را انتخاب کنید."
	}
	if len(errs) > 0 {
		return FieldErr(errs)
	}
	if r.Method == http.MethodPost {
		res, err := dbExec(r.Context(), s.DB, `INSERT INTO units(org_id, name, kind, seat_limit) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/)`, orgID, strings.TrimSpace(in.Name), in.Kind, seatLimit)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		writeJSON(w, 201, H{"id": id, "ok": true})
		return nil
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var org int64
	var used int
	if err := dbQueryRow(r.Context(), s.DB, `SELECT org_id, (SELECT count(*) FROM users WHERE unit_id=?/*$1*/ AND active) FROM units WHERE id=?/*$1*/`, id).Scan(&org, &used); err != nil {
		return ErrNotFound
	}
	if !u.Is(SA) && org != u.OrgID {
		return ErrNotFound
	}
	if seatLimit < used {
		return FieldErr(map[string]string{"seat_limit": fmt.Sprintf("این واحد %d کاربر فعال دارد؛ ابتدا کاربرانی را غیرفعال کنید.", used)})
	}
	_, err = dbExec(r.Context(), s.DB, `UPDATE units SET name=?/*$2*/, kind=?/*$3*/, seat_limit=?/*$4*/ WHERE id=?/*$1*/`, id, strings.TrimSpace(in.Name), in.Kind, seatLimit)
	if err != nil {
		return err
	}
	writeJSON(w, 200, H{"ok": true})
	return nil
}

// unitDelete removes a unit that has no active members.
func (s *Server) unitDelete(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	ctx := r.Context()
	var name string
	var org int64
	if err := dbQueryRow(ctx, s.DB, `SELECT name, org_id FROM units WHERE id=?/*$1*/`, id).Scan(&name, &org); err != nil {
		return ErrNotFound
	}
	if !u.Is(SA) && org != u.OrgID {
		return ErrNotFound
	}
	var members int
	if err := dbQueryRow(ctx, s.DB, `SELECT count(*) FROM users WHERE unit_id=?/*$1*/ AND active`, id).Scan(&members); err != nil {
		return err
	}
	if members > 0 {
		return FieldErr(map[string]string{"id": fmt.Sprintf("این واحد %d کاربر فعال دارد؛ ابتدا کاربران را به واحد دیگری منتقل یا غیرفعال کنید.", members)})
	}
	if _, err := dbExec(ctx, s.DB, `DELETE FROM units WHERE id=?/*$1*/`, id); err != nil {
		return err
	}
	s.audit(r, u, "system", "حذف واحد", "unit", fmt.Sprint(id), name)
	writeJSON(w, 200, H{"ok": true, "detail": "واحد «" + name + "» حذف شد."})
	return nil
}

// ---------- users ----------
const userCols = `u.id, u.username, u.full_name AS name, u.email, u.phone, u.role, u.job_title, u.company, u.active,
	u.org_id, o.name AS org, u.unit_id, un.name AS unit, u.last_login, u.created_at,
	(SELECT count(*) FROM tasks t WHERE t.assignee_id=u.id AND t.status NOT IN ('done','rejected')) AS open_tasks,
	(SELECT COALESCE(sum(p.points),0) FROM staff_points p WHERE p.user_id=u.id) AS points`

func (s *Server) userList(w http.ResponseWriter, r *http.Request, u *User) error {
	wh := &Where{}
	if !u.Is(SA) {
		wh.Add("u.org_id=?", u.OrgID)
	} else if o := q(r, "org"); o != "" {
		wh.Add("u.org_id=?", o)
	}
	if v := NormalizeFA(q(r, "q")); v != "" {
		like := "%" + v + "%"
		wh.Add("(lower(u.username) LIKE ? OR lower(u.full_name) LIKE ? OR lower(u.email) LIKE ? OR lower(u.job_title) LIKE ? OR lower(u.company) LIKE ?)", like, like, like, like, like)
	}
	if v := qList(r, "role"); len(v) > 0 {
		wh.Add("u.role IN (?)", v)
	}
	if v := q(r, "unit"); v != "" {
		wh.Add("u.unit_id=?", v)
	}
	if v := q(r, "active"); v == "1" || v == "0" {
		wh.Add("u.active=?", v == "1")
	}
	base := `FROM users u LEFT JOIN organizations o ON o.id=u.org_id LEFT JOIN units un ON un.id=u.unit_id WHERE ` + wh.SQL()
	if wantsExcel(r) {
		items, err := s.list(r.Context(), "SELECT "+userCols+" "+base+" ORDER BY o.name, u.role, u.full_name", wh.Args...)
		if err != nil {
			return err
		}
		rows := [][]any{}
		for _, m := range items {
			rows = append(rows, []any{m["username"], m["name"], RoleLabels[fmt.Sprint(m["role"])], m["org"], m["unit"], m["job_title"], m["company"], m["email"], m["phone"], yesNo(m["active"]), m["last_login"], m["open_tasks"], m["points"]})
		}
		return s.excel(w, r, u, "فهرست کاربران", []Col{{"نام کاربری", 15}, {"نام", 22}, {"نقش", 20}, {"سازمان", 18}, {"واحد", 16}, {"سمت", 16}, {"شرکت مشتری", 16}, {"ایمیل", 24}, {"تلفن", 14}, {"فعال", 7}, {"آخرین ورود", 17}, {"تسک باز", 9}, {"امتیاز", 8}}, rows, H{"جستجو": q(r, "q")}, nil, "Users")
	}
	res, err := s.page(r, userCols, base, "o.name, u.role, u.full_name", wh.Args, 25)
	if err != nil {
		return err
	}
	for _, m := range res["results"].([]map[string]any) {
		m["role_label"] = RoleLabels[fmt.Sprint(m["role"])]
	}
	writeJSON(w, 200, res)
	return nil
}

var usernameRe = regexp.MustCompile(`^[a-z][a-z0-9_.\-]{2,40}$`)

type userIn struct {
	Username string        `json:"username"`
	Password string        `json:"password"`
	FullName string        `json:"name"`
	Email    string        `json:"email"`
	Phone    string        `json:"phone"`
	Role     string        `json:"role"`
	JobTitle string        `json:"job_title"`
	Company  string        `json:"company"`
	OrgID    flexibleInt64 `json:"org_id"`
	UnitID   flexibleInt64 `json:"unit_id"`
	Active   flexibleBool  `json:"active"`
}

// seatCheck enforces the org and unit seat limits that the super admin / org manager set.
func (s *Server) seatCheck(ctx context.Context, orgID, unitID, exceptUser int64, role string) error {
	if role == CUS || role == SA {
		return nil
	}
	var limit, used int
	if orgID != 0 {
		if err := dbQueryRow(ctx, s.DB, `SELECT seat_limit, (SELECT count(*) FROM users WHERE org_id=?/*$1*/ AND active AND role NOT IN ('customer','super_admin') AND id<>?/*$2*/) FROM organizations WHERE id=?/*$1*/`, orgID, exceptUser).Scan(&limit, &used); err != nil {
			return err
		}
		if limit > 0 && used >= limit {
			return Bad(fmt.Sprintf("ظرفیت کاربران سازمان تکمیل است (%d نفر). مدیر ارشد باید سقف را افزایش دهد.", limit))
		}
	}
	if unitID != 0 {
		if err := dbQueryRow(ctx, s.DB, `SELECT seat_limit, (SELECT count(*) FROM users WHERE unit_id=?/*$1*/ AND active AND id<>?/*$2*/) FROM units WHERE id=?/*$1*/`, unitID, exceptUser).Scan(&limit, &used); err != nil {
			return err
		}
		if limit > 0 && used >= limit {
			return Bad(fmt.Sprintf("ظرفیت این واحد تکمیل است (%d نفر).", limit))
		}
	}
	return nil
}

func (s *Server) userSave(w http.ResponseWriter, r *http.Request, u *User) error {
	var in userIn
	if err := decode(r, &in); err != nil {
		return err
	}
	orgID := int64(in.OrgID)
	unitID := int64(in.UnitID)
	creating := r.Method == http.MethodPost
	var id int64
	var prev struct {
		org, unit int64
		role      string
		active    bool
	}
	if !creating {
		var err error
		if id, err = pathID(r, "id"); err != nil {
			return err
		}
		var org, unit *int64
		if err := dbQueryRow(r.Context(), s.DB, `SELECT org_id, unit_id, role, active FROM users WHERE id=?/*$1*/`, id).Scan(&org, &unit, &prev.role, &prev.active); err != nil {
			return ErrNotFound
		}
		if org != nil {
			prev.org = *org
		}
		if unit != nil {
			prev.unit = *unit
		}
		if !u.Is(SA) && (prev.org != u.OrgID || prev.role == SA || (prev.role == OM && u.ID != id)) {
			return ErrForbidden
		}
	}
	in.Username = strings.ToLower(strings.TrimSpace(EnDigits(in.Username)))
	errs := map[string]string{}
	if creating && !usernameRe.MatchString(in.Username) {
		errs["username"] = "نام کاربری باید با حرف لاتین شروع شود و ۳ تا ۴۰ کاراکتر (حروف کوچک، عدد، _ . -) باشد."
	}
	if strings.TrimSpace(in.FullName) == "" {
		errs["name"] = "نام و نام خانوادگی لازم است."
	}
	if _, ok := RoleLabels[in.Role]; !ok {
		errs["role"] = "نقش معتبر نیست."
	}
	if !u.Is(SA) {
		orgID = u.OrgID
		if in.Role == SA || in.Role == OM {
			errs["role"] = "تعریف مدیر ارشد یا مدیر سازمان فقط با مدیر ارشد پلتفرم است."
		}
	}
	if in.Role != SA && orgID == 0 {
		errs["org_id"] = "سازمان را انتخاب کنید."
	}
	if unitID != 0 {
		var uo int64
		if err := dbQueryRow(r.Context(), s.DB, `SELECT org_id FROM units WHERE id=?/*$1*/`, unitID).Scan(&uo); err != nil || orgID == 0 || uo != orgID {
			errs["unit_id"] = "واحد انتخاب‌شده متعلق به این سازمان نیست."
		}
	}
	if creating || in.Password != "" {
		if m := validPassword(in.Password); m != "" {
			errs["password"] = m
		}
	}
	if len(errs) > 0 {
		return FieldErr(errs)
	}
	active := !in.Active.Valid || in.Active.Value
	if active && (creating || !prev.active || prev.unit != unitID || prev.org != orgID || (prev.role == CUS) != (in.Role == CUS)) {
		if err := s.seatCheck(r.Context(), orgID, unitID, id, in.Role); err != nil {
			return err
		}
	}
	if creating {
		res, err := dbExec(r.Context(), s.DB, `INSERT INTO users(username, password_hash, full_name, email, phone, role, job_title, company, org_id, unit_id, active)
			VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/,?/*$9*/,?/*$10*/,?/*$11*/)`, in.Username, hashPassword(in.Password), strings.TrimSpace(in.FullName),
			in.Email, in.Phone, in.Role, in.JobTitle, in.Company, nzID(orgID), nzID(unitID), active)
		if err != nil {
			return err
		}
		id, _ = res.LastInsertId()
		s.audit(r, u, "user", "ایجاد کاربر", "user", in.Username, RoleLabels[in.Role])
		writeJSON(w, 201, H{"id": id, "ok": true})
		return nil
	}
	if id == u.ID {
		active = true
		in.Role = u.Role
	}
	_, err := dbExec(r.Context(), s.DB, `UPDATE users SET full_name=?/*$2*/, email=?/*$3*/, phone=?/*$4*/, role=?/*$5*/, job_title=?/*$6*/, company=?/*$7*/, org_id=?/*$8*/, unit_id=?/*$9*/, active=?/*$10*/ WHERE id=?/*$1*/`,
		id, strings.TrimSpace(in.FullName), in.Email, in.Phone, in.Role, in.JobTitle, in.Company, nzID(orgID), nzID(unitID), active)
	if err != nil {
		return err
	}
	if in.Password != "" {
		_, _ = dbExec(r.Context(), s.DB, `UPDATE users SET password_hash=?/*$2*/, failed_logins=0, locked_until=NULL WHERE id=?/*$1*/`, id, hashPassword(in.Password))
	}
	forgetUser(id)
	writeJSON(w, 200, H{"ok": true})
	return nil
}

func (s *Server) userGet(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	m, err := s.one(r.Context(), "SELECT "+userCols+" FROM users u LEFT JOIN organizations o ON o.id=u.org_id LEFT JOIN units un ON un.id=u.unit_id WHERE u.id=?/*$1*/", id)
	if err != nil {
		return err
	}
	if !u.Is(SA) && toInt64(m["org_id"]) != u.OrgID {
		return ErrNotFound
	}
	writeJSON(w, 200, m)
	return nil
}

// inboxAccess records that the super admin opened an employee's inbox. Every
// later change is written to audit_logs and task_history under the admin's name.
func (s *Server) inboxAccess(w http.ResponseWriter, r *http.Request, u *User) error {
	if !u.Is(SA) {
		return ErrForbidden
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var name, username string
	if err := dbQueryRow(r.Context(), s.DB, `SELECT full_name, username FROM users WHERE id=?/*$1*/`, id).Scan(&name, &username); err != nil {
		return ErrNotFound
	}
	if id == u.ID {
		return Bad("این کارتابل متعلق به خود شماست.")
	}
	s.audit(r, u, "user", "ورود به کارتابل کارمند", "user", username, name)
	writeJSON(w, 200, H{"ok": true, "name": name})
	return nil
}

// job titles are just a reusable picker for the "سمت" field; they do not change roles or permissions.
func (s *Server) jobTitleList(w http.ResponseWriter, r *http.Request, u *User) error {
	var items []map[string]any
	var err error
	if u.OrgID == 0 {
		items, err = s.list(r.Context(), `SELECT id, name FROM job_titles ORDER BY name`)
	} else {
		items, err = s.list(r.Context(), `SELECT id, name FROM job_titles WHERE org_id IS NULL OR org_id=?/*$1*/ ORDER BY name`, u.OrgID)
	}
	if err != nil {
		return err
	}
	writeJSON(w, 200, items)
	return nil
}

func (s *Server) jobTitleSave(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Name string `json:"name"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len([]rune(in.Name)) > 80 {
		return FieldErr(map[string]string{"name": "نام سمت باید بین ۱ تا ۸۰ کاراکتر باشد."})
	}
	var existing int64
	if dbQueryRow(r.Context(), s.DB, `SELECT id FROM job_titles WHERE lower(name)=lower(?/*$1*/)`, in.Name).Scan(&existing) == nil {
		writeJSON(w, 200, H{"id": existing, "name": in.Name, "detail": "این سمت قبلاً تعریف شده است."})
		return nil
	}
	res, err := dbExec(r.Context(), s.DB, `INSERT INTO job_titles(name, org_id, created_by) VALUES (?/*$1*/,?/*$2*/,?/*$3*/)`,
		in.Name, nzID(u.OrgID), u.ID)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	s.audit(r, u, "user", "تعریف سمت", "job_title", fmt.Sprint(id), in.Name)
	writeJSON(w, 201, H{"id": id, "name": in.Name})
	return nil
}

// jobTitleUpdate renames a picker entry and fixes users who still carry the old text.
func (s *Server) jobTitleUpdate(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var old string
	var org *int64
	if err := dbQueryRow(r.Context(), s.DB, `SELECT name, org_id FROM job_titles WHERE id=?/*$1*/`, id).Scan(&old, &org); err != nil {
		return ErrNotFound
	}
	if !u.Is(SA) && !is(org, u.OrgID) {
		return ErrForbidden
	}
	var in struct {
		Name string `json:"name"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len([]rune(in.Name)) > 80 {
		return FieldErr(map[string]string{"name": "نام سمت باید بین ۱ تا ۸۰ کاراکتر باشد."})
	}
	if strings.EqualFold(old, in.Name) {
		writeJSON(w, 200, H{"ok": true, "name": in.Name})
		return nil
	}
	var dup int64
	if dbQueryRow(r.Context(), s.DB, `SELECT id FROM job_titles WHERE lower(name)=lower(?/*$1*/) AND id<>?/*$2*/`, in.Name, id).Scan(&dup) == nil {
		return FieldErr(map[string]string{"name": "سمتی با این نام وجود دارد."})
	}
	scope := u.OrgID
	if u.Is(SA) {
		scope = 0
	}
	tx, err := s.DB.BeginTx(r.Context(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := dbExec(r.Context(), tx, `UPDATE job_titles SET name=?/*$2*/ WHERE id=?/*$1*/`, id, in.Name); err != nil {
		return err
	}
	if _, err := dbExec(r.Context(), tx, `UPDATE users SET job_title=?/*$2*/ WHERE job_title=?/*$1*/ AND (?/*$3*/=0 OR org_id=?/*$3*/)`, old, in.Name, scope); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.audit(r, u, "user", "ویرایش سمت", "job_title", fmt.Sprint(id), old+" → "+in.Name)
	writeJSON(w, 200, H{"ok": true, "name": in.Name})
	return nil
}

// jobTitleDelete removes a wrong picker entry and clears it from users in scope.
func (s *Server) jobTitleDelete(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var old string
	var org *int64
	if err := dbQueryRow(r.Context(), s.DB, `SELECT name, org_id FROM job_titles WHERE id=?/*$1*/`, id).Scan(&old, &org); err != nil {
		return ErrNotFound
	}
	if !u.Is(SA) && !is(org, u.OrgID) {
		return ErrForbidden
	}
	scope := u.OrgID
	if u.Is(SA) {
		scope = 0
	}
	tx, err := s.DB.BeginTx(r.Context(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := dbExec(r.Context(), tx, `DELETE FROM job_titles WHERE id=?/*$1*/`, id); err != nil {
		return err
	}
	if _, err := dbExec(r.Context(), tx, `UPDATE users SET job_title='' WHERE job_title=?/*$1*/ AND (?/*$2*/=0 OR org_id=?/*$2*/)`, old, scope); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.audit(r, u, "user", "حذف سمت", "job_title", fmt.Sprint(id), old)
	writeJSON(w, 200, H{"ok": true, "detail": "سمت حذف شد."})
	return nil
}

// userDelete is deliberately narrow: only managers of the Users & Roles page,
// never yourself, never a super admin, and never the last active org manager.
func (s *Server) userDelete(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if id == u.ID {
		return Bad("نمی‌توانید حساب خودتان را حذف کنید.")
	}
	var role string
	var org *int64
	var name string
	if err := dbQueryRow(r.Context(), s.DB, `SELECT role, org_id, full_name FROM users WHERE id=?/*$1*/`, id).Scan(&role, &org, &name); err != nil {
		return ErrNotFound
	}
	if role == SA {
		return ErrForbidden
	}
	if !u.Is(SA) {
		if !is(org, u.OrgID) || role == OM {
			return ErrForbidden
		}
	}
	if role == OM {
		if org == nil || *org == 0 {
			return ErrForbidden
		}
		var n int
		if err := dbQueryRow(r.Context(), s.DB, `SELECT count(*) FROM users WHERE role='org_manager' AND active AND org_id=?/*$1*/`, *org).Scan(&n); err != nil {
			return err
		}
		if n <= 1 {
			return Bad("آخرین مدیر سازمان را نمی‌توان حذف کرد.")
		}
	}
	if _, err := dbExec(r.Context(), s.DB, `DELETE FROM users WHERE id=?/*$1*/`, id); err != nil {
		return err
	}
	forgetUser(id)
	s.audit(r, u, "user", "حذف کاربر", "user", fmt.Sprint(id), name)
	writeJSON(w, 200, H{"ok": true, "detail": "کاربر حذف شد."})
	return nil
}

// people: lightweight list for pickers (assignment, referral, mail). Scoped to the caller's org.
func (s *Server) people(w http.ResponseWriter, r *http.Request, u *User) error {
	wh := &Where{}
	wh.Add("u.active")
	if !u.Is(SA) {
		wh.Add("u.org_id=?", u.OrgID)
	} else if o := q(r, "org"); o != "" {
		wh.Add("u.org_id=?", o)
	}
	if v := qList(r, "role"); len(v) > 0 {
		wh.Add("u.role IN (?)", v)
	}
	if v := q(r, "unit"); v != "" {
		wh.Add("u.unit_id=?", v)
	}
	if u.Is(CUS) { // customers only see the staff who serve them
		wh.Add("u.role IN ('supervisor','support','project_manager')")
	}
	if v := NormalizeFA(q(r, "q")); v != "" {
		wh.Add("(lower(u.full_name) LIKE ? OR lower(u.username) LIKE ?)", "%"+v+"%", "%"+v+"%")
	}
	items, err := s.list(r.Context(), `SELECT u.id, u.full_name AS name, u.username, u.role, u.unit_id, un.name AS unit, u.org_id
		FROM users u LEFT JOIN units un ON un.id=u.unit_id WHERE `+wh.SQL()+` ORDER BY u.full_name LIMIT 300`, wh.Args...)
	if err != nil {
		return err
	}
	for _, m := range items {
		m["role_label"] = RoleLabels[fmt.Sprint(m["role"])]
	}
	writeJSON(w, 200, items)
	return nil
}

func yesNo(v any) string {
	if b, ok := v.(bool); ok && b {
		return "بله"
	}
	return "خیر"
}

func toInt64(v any) int64 {
	switch t := v.(type) {
	case int64:
		return t
	case int32:
		return int64(t)
	case int:
		return int64(t)
	case float64:
		return int64(t)
	}
	return 0
}
