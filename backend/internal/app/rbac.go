package app

// Roles
const (
	SA  = "super_admin"     // مدیر ارشد پلتفرم
	OM  = "org_manager"     // مدیر سازمان
	PM  = "project_manager" // مدیر پروژه (اسکرام مستر)
	SV  = "supervisor"      // ناظر / مدیر واحد
	DEV = "developer"       // مهندس نرم‌افزار
	SUP = "support"         // کارشناس پشتیبانی و عملیات
	CUS = "customer"        // کاربر مشتری
)

var RoleLabels = map[string]string{
	SA: "مدیر ارشد پلتفرم", OM: "مدیر سازمان", PM: "مدیر پروژه (اسکرام مستر)", SV: "ناظر / مدیر واحد",
	DEV: "مهندس نرم‌افزار", SUP: "کارشناس پشتیبانی و عملیات", CUS: "کاربر مشتری",
}
var RoleOrder = []string{SA, OM, PM, SV, DEV, SUP, CUS}

// Role groups used by routes
var (
	All        = []string{SA, OM, PM, SV, DEV, SUP, CUS}
	Staff      = []string{SA, OM, PM, SV, DEV, SUP}
	Managers   = []string{SA, OM, PM, SV} // see the whole organization, edit and assign tasks
	TopMgmt    = []string{SA, OM}
	OnlySA     = []string{SA}
	Referrers  = []string{SA, OM, PM, SV, SUP, CUS}
	TicketDesk = []string{SA, OM, SV, SUP, PM}
	Reporters  = []string{SA, OM, PM, SV}
	Reviewers  = []string{SA, OM, SV, PM}
	FinanceMgr = []string{SA, OM}
)

type User struct {
	ID       int64  `json:"id"`
	OrgID    int64  `json:"org_id"`
	UnitID   int64  `json:"unit_id"`
	Username string `json:"username"`
	FullName string `json:"name"`
	Role     string `json:"role"`
}

func (u *User) Is(roles ...string) bool { return contains(roles, u.Role) }
func (u *User) IsManager() bool         { return u.Is(Managers...) }

func allowed(u *User, roles []string) bool {
	if roles == nil {
		return true
	}
	return u != nil && contains(roles, u.Role)
}

// Perms is sent to the Angular app to build each role's menu. The server still checks every request.
func Perms(role string) map[string]bool {
	is := func(rs ...string) bool { return contains(rs, role) }
	return map[string]bool{
		"org_wide":        is(SA, OM, PM, SV),
		"platform":        is(SA),
		"tasks_create":    is(SA, OM, PM, SV, SUP, CUS),
		"tasks_manage":    is(SA, OM, PM, SV),
		"tasks_refer":     is(Referrers...),
		"task_store":      is(SA, OM, PM, SV),
		"subtasks":        true,
		"projects":        is(SA, OM, PM, SV, DEV, SUP, CUS),
		"projects_manage": is(SA, OM, PM),
		"board":           is(SA, OM, PM, SV, DEV, SUP),
		"tickets":         true,
		"tickets_desk":    is(TicketDesk...),
		"mail":            true,
		"letters":         is(Staff...),
		"letters_review":  is(SA, OM, SV),
		"code_reviews":    is(SA, OM, PM, SV, DEV),
		"code_review_do":  is(SA, OM, SV, PM),
		"followups":       is(SA, OM, PM, SV, SUP),
		"satisfaction":    is(SA, OM, PM, SV, SUP, CUS),
		"payments":        is(SA, OM, CUS),
		"payments_manage": is(SA, OM),
		"reports":         is(Reporters...),
		"users":           is(SA, OM),
		"orgs":            is(SA),
		"units":           is(SA, OM),
		"audit":           is(SA, OM),
		"api_explorer":    is(SA),
		"agent":           true,
		"agent_console":   is(SA),
		"knowledge":       is(SA, OM, SV),
		"points":          is(SA, OM, PM, SV),
		"points_report":   is(SA, OM, PM, SV),
		"points_manage":   is(SA, OM, PM, SV),
		"my_score":        is(SA, OM, PM, SV, DEV, SUP),
	}
}

// Task status flow
var TaskStatuses = []string{"new", "todo", "in_progress", "review", "done", "rejected"}
var TaskStatusLabels = map[string]string{"new": "جدید (در انتظار ارجاع)", "todo": "آماده انجام", "in_progress": "در حال انجام",
	"review": "بازبینی", "done": "انجام‌شده", "rejected": "رد شده"}

// Moves an assignee (developer/support) may make on their own task. Closing is the manager's call.
var WorkerMoves = map[string][]string{
	"new":         {"todo", "in_progress"},
	"todo":        {"in_progress"},
	"in_progress": {"review", "todo"},
	"review":      {"in_progress"},
}

var PriorityLabels = map[string]string{"low": "کم", "medium": "متوسط", "high": "زیاد", "critical": "بحرانی"}
var PriorityOrder = []string{"critical", "high", "medium", "low"}
var TaskTypeLabels = map[string]string{"task": "تسک", "bug": "باگ / خطا", "feature": "قابلیت جدید", "request": "درخواست مشتری",
	"support": "پشتیبانی", "improvement": "بهبود"}
var TicketStatusLabels = map[string]string{"open": "باز", "in_progress": "در حال بررسی", "waiting_customer": "در انتظار مشتری",
	"answered": "پاسخ داده شده", "closed": "بسته"}
var UnitKinds = map[string]string{"dev": "توسعه نرم‌افزار", "support": "پشتیبانی", "ops": "عملیات", "qa": "تضمین کیفیت", "other": "سایر"}
var LetterStatusLabels = map[string]string{"submitted": "ارسال‌شده", "under_review": "در حال بررسی", "approved": "تأیید", "rejected": "رد", "returned": "برگشت برای اصلاح"}
var LetterKinds = map[string]string{"internal": "داخلی", "request": "درخواست", "report": "گزارش", "contract": "قرارداد"}
var ReviewStatusLabels = map[string]string{"pending": "در انتظار بررسی", "approved": "تأیید", "changes_requested": "نیاز به اصلاح", "rejected": "رد"}
var FollowupStatusLabels = map[string]string{"open": "باز", "in_progress": "در حال پیگیری", "resolved": "رسیدگی‌شده"}
var SeverityLabels = map[string]string{"info": "اطلاع", "normal": "عادی", "high": "مهم", "critical": "بحرانی"}
var PaymentStatusLabels = map[string]string{"pending": "در انتظار تأیید", "confirmed": "تأییدشده", "rejected": "رد شده"}
var PaymentMethods = map[string]string{"transfer": "کارت‌به‌کارت / حواله", "card": "کارتخوان", "cheque": "چک", "cash": "نقد", "online": "درگاه آنلاین"}
var ProjectStatusLabels = map[string]string{"active": "فعال", "on_hold": "متوقف", "done": "تمام‌شده", "archived": "بایگانی"}
var AuditCategories = map[string]string{"auth": "ورود و امنیت", "user": "کاربران و سازمان", "task": "تسک‌ها", "ticket": "تیکت و ارتباطات",
	"project": "پروژه‌ها", "finance": "مالی و رضایت", "agent": "ایجنت", "export": "خروجی اکسل", "review": "نظارت", "system": "سیستم"}

func choices(m map[string]string, order []string) []H {
	out := []H{}
	if order == nil {
		for k, v := range m {
			out = append(out, H{"value": k, "label": v})
		}
		return out
	}
	for _, k := range order {
		out = append(out, H{"value": k, "label": m[k]})
	}
	return out
}
