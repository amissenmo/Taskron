package app

import (
	"net/http"
	"time"
)

const (
	GET    = http.MethodGet
	POST   = http.MethodPost
	PATCH  = http.MethodPatch
	PUT    = http.MethodPut
	DELETE = http.MethodDelete
)

// registerRoutes is the single source of truth for the API: every line here also appears,
// with its roles and a sample body, on the super admin's API page.
func (s *Server) registerRoutes() {
	s.public(GET, "/health", "system", "وضعیت سرویس", func(w http.ResponseWriter, r *http.Request) error {
		writeJSON(w, 200, H{"ok": true, "time": time.Now().Format(time.RFC3339)})
		return nil
	})
	s.public(POST, "/auth/login", "auth", "ورود و دریافت توکن", s.login, sample(`{"username": "admin", "password": "Demo@12345"}`))
	s.public(POST, "/auth/refresh", "auth", "تمدید توکن", s.refresh, sample(`{"refresh": "..."}`))
	s.route(POST, "/auth/logout", "auth", "خروج", All, s.logout)
	s.route(GET, "/auth/me", "auth", "اطلاعات کاربر جاری", All, s.me)
	s.route(POST, "/auth/password", "auth", "تغییر رمز عبور", All, s.changePassword, sample(`{"old_password": "", "new_password1": "", "new_password2": ""}`))
	s.route(GET, "/auth/2fa/status", "auth", "وضعیت تایید دومرحله‌ای", All, s.totpStatus)
	s.route(POST, "/auth/2fa/setup", "auth", "شروع راه‌اندازی تایید دومرحله‌ای", All, s.totpSetup, sample(`{}`))
	s.route(POST, "/auth/2fa/enable", "auth", "فعال‌سازی تایید دومرحله‌ای", All, s.totpEnable, sample(`{"code": "123456"}`))
	s.route(POST, "/auth/2fa/disable", "auth", "غیرفعال‌سازی تایید دومرحله‌ای", All, s.totpDisable, sample(`{"code": "123456"}`))
	s.route(GET, "/meta", "system", "برچسب‌ها و گزینه‌ها", All, s.meta)
	s.route(GET, "/dashboard", "system", "داشبورد نقش", All, s.dashboard)
	s.route(GET, "/counters", "notifications", "شمارنده‌های منو", All, s.counters)
	s.route(GET, "/notifications", "notifications", "اعلان‌ها", All, s.notifications)
	s.route(POST, "/notifications/read", "notifications", "خواندن اعلان‌ها", All, s.notificationsRead)
	s.route(DELETE, "/my-messages/{kind}/{id}", "notifications", "حذف پیام از نمای کاربر", All, s.dismissUserMessage)

	// trash & soft-delete
	s.route(GET, "/trash", "system", "سطل زباله محدود", All, s.trashList)
	s.route(POST, "/trash/{kind}/{id}/restore", "system", "بازیابی از سطل زباله", All, s.trashRestore)
	s.route(POST, "/trash/{kind}/{id}/purge", "system", "حذف دائمی از سطل زباله", OnlySA, s.trashPurge)
	s.route(POST, "/letters/{id}/archive", "letters", "آرشیو نامه", Staff, s.letterArchive)

	// organization
	s.route(GET, "/orgs", "orgs", "فهرست سازمان‌ها", OnlySA, s.orgList, exports)
	s.route(POST, "/orgs", "orgs", "ایجاد سازمان", OnlySA, s.orgSave, sample(`{"name": "سازمان جدید", "seat_limit": 50}`))
	s.route(PATCH, "/orgs/{id}", "orgs", "ویرایش سازمان و سقف کاربران", OnlySA, s.orgSave, sample(`{"name": "سازمان نمونه", "seat_limit": 80, "active": true}`))
	s.route(DELETE, "/orgs/{id}", "orgs", "حذف سازمان", OnlySA, s.orgDelete)
	s.route(GET, "/units", "orgs", "فهرست واحدها", TopMgmt, s.unitList, exports)
	s.route(POST, "/units", "orgs", "ایجاد واحد", TopMgmt, s.unitSave, sample(`{"name": "واحد توسعه", "kind": "تضمین کیفیت", "seat_limit": 15, "org_id": 1}`))
	s.route(PATCH, "/units/{id}", "orgs", "ویرایش واحد", TopMgmt, s.unitSave)
	s.route(DELETE, "/units/{id}", "orgs", "حذف واحد", TopMgmt, s.unitDelete)
	s.route(GET, "/users", "users", "فهرست کاربران", TopMgmt, s.userList, exports)
	s.route(POST, "/users", "users", "ایجاد کاربر", TopMgmt, s.userSave, sample(`{"username": "new.user", "password": "Strong123", "name": "نام کاربر", "role": "developer", "org_id": 1, "unit_id": 1}`))
	s.route(GET, "/users/{id}", "users", "جزئیات کاربر", TopMgmt, s.userGet)
	s.route(POST, "/users/{id}/inbox-access", "users", "ورود به کارتابل کارمند", TopMgmt, s.inboxAccess, sample(`{}`))
	s.route(PATCH, "/users/{id}", "users", "ویرایش کاربر", TopMgmt, s.userSave)
	s.route(DELETE, "/users/{id}", "users", "حذف کاربر", TopMgmt, s.userDelete)
	s.route(GET, "/job-titles", "users", "فهرست سمت‌های قابل انتخاب", TopMgmt, s.jobTitleList)
	s.route(POST, "/job-titles", "users", "تعریف سمت جدید", TopMgmt, s.jobTitleSave, sample(`{"name": "مدیر محصول"}`))
	s.route(PATCH, "/job-titles/{id}", "users", "ویرایش سمت", TopMgmt, s.jobTitleUpdate, sample(`{"name": "مدیر محصول ارشد"}`))
	s.route(DELETE, "/job-titles/{id}", "users", "حذف سمت", TopMgmt, s.jobTitleDelete)
	s.route(GET, "/people", "users", "انتخاب‌گر افراد", All, s.people)

	// projects & tasks
	s.route(GET, "/projects", "projects", "فهرست پروژه‌ها", All, s.projectList, exports)
	s.route(POST, "/projects", "projects", "ایجاد پروژه", []string{SA, OM, PM}, s.projectSave, sample(`{"key": "CRM", "name": "پروژه CRM", "methodology": "scrum", "customer_id": null}`))
	s.route(GET, "/projects/{id}", "projects", "جزئیات پروژه", All, s.projectGet)
	s.route(PATCH, "/projects/{id}", "projects", "ویرایش پروژه", []string{SA, OM, PM}, s.projectSave)
	s.route(DELETE, "/projects/{id}", "projects", "حذف پروژه", []string{SA, OM, PM}, s.projectDelete)
	s.route(GET, "/projects/{id}/board", "projects", "برد کانبان پروژه", Staff, s.projectBoard)
	s.route(GET, "/tasks", "tasks", "جستجو و فهرست تسک‌ها", All, s.taskList, exports)
	s.route(POST, "/tasks", "tasks", "تعریف تسک یا زیرتسک", All, s.taskCreate, sample(`{"title": "خطای ورود با کد ملی", "type": "bug", "category": "ورود", "priority": "high", "project_id": 1, "parent_key": "", "due_date": "1405/10/01"}`))
	s.route(GET, "/tasks/categories", "tasks", "موضوعات تسک", All, s.taskCategories)
	s.route(GET, "/tasks/{key}", "tasks", "جزئیات تسک", All, s.taskGet)
	s.route(PATCH, "/tasks/{key}", "tasks", "ویرایش تسک", All, s.taskUpdate, sample(`{"title": "...", "status": "in_progress", "priority": "high", "assignee_id": 5, "resolution": "...", "subtask_updates": [{"id": 12, "title": "...", "description": "...", "type": "task", "category": "", "priority": "high", "status": "todo", "assignee_id": 5, "due_date": "", "estimate_hours": 2, "spent_hours": 0, "resolution": "", "rating": 0}]}`))
	s.route(PATCH, "/tasks/{key}/resolution", "tasks", "ذخیره راه‌حل تسک", All, s.taskResolutionSave, sample(`{"resolution": "راه‌حل نهایی", "spent_hours": 1.5}`))
	// Super admin purges a task with everything under it (subtasks + uploaded files).
	// Managers and the creator may only remove a task that has no work recorded on it.
	s.route(DELETE, "/tasks/{key}", "tasks", "حذف / تخلیه کامل تسک", All, s.taskDelete)
	s.route(GET, "/tasks/{key}/attachments", "tasks", "فایل‌های پیوست تسک", All, s.taskAttachments)
	s.route(POST, "/tasks/{key}/attachments", "tasks", "بارگذاری فایل پیوست", All, s.taskUpload)
	s.route(GET, "/tasks/{key}/attachments/{id}", "tasks", "دریافت فایل پیوست", All, s.taskAttachmentFile)
	s.route(PUT, "/tasks/{key}/attachments/{id}", "tasks", "جایگزینی فایل پیوست", All, s.taskAttachmentReplace)
	s.route(DELETE, "/tasks/{key}/attachments/{id}", "tasks", "حذف فایل پیوست", All, s.taskAttachmentDelete)
	s.route(POST, "/tasks/{key}/status", "tasks", "تغییر وضعیت تسک", All, s.taskStatus, sample(`{"status": "in_progress", "resolution": ""}`))
	s.route(GET, "/tasks/{key}/refer-targets", "tasks", "گیرندگان مجاز ارجاع", Referrers, s.referTargets)
	s.route(POST, "/tasks/{key}/refer", "tasks", "ارجاع تسک", Referrers, s.taskRefer, sample(`{"to_user": 4, "to_unit": 0, "note": "لطفاً بررسی شود"}`))
	s.route(GET, "/task-store", "tasks", "انبار تسک (ارجاع و امتیازدهی)", Managers, s.taskStore)
	s.route(POST, "/task-store/bulk-delete", "tasks", "حذف گروهی تسک‌ها", OnlySA, s.taskStoreBulkDelete)
	s.route(POST, "/task-store/bulk-update", "tasks", "ویرایش گروهی تسک‌ها", Managers, s.taskStoreBulkUpdate)
	s.route(POST, "/tasks/{key}/comments", "tasks", "ثبت نظر روی تسک", All, s.taskComment, sample(`{"body": "@username متن نظر", "internal": false}`))

	// tickets & mail
	s.route(GET, "/tickets", "tickets", "فهرست تیکت‌ها", All, s.ticketList, exports)
	s.route(POST, "/tickets", "tickets", "ثبت تیکت", []string{CUS, SUP, SV, OM, SA}, s.ticketCreate, sample(`{"subject": "عدم دریافت پیامک", "body": "...", "category": "پیامک", "priority": "high"}`))
	s.route(GET, "/tickets/{id}", "tickets", "جزئیات تیکت", All, s.ticketGet)
	s.route(PATCH, "/tickets/{id}", "tickets", "تغییر وضعیت/مسئول تیکت", All, s.ticketUpdate, sample(`{"status": "closed", "resolution": "..."}`))
	s.route(POST, "/tickets/{id}/messages", "tickets", "پاسخ به تیکت", All, s.ticketReply, sample(`{"body": "...", "internal": false}`))
	s.route(GET, "/mail", "mail", "صندوق پیام‌ها", All, s.mailList)
	s.route(POST, "/mail", "mail", "ارسال پیام", All, s.mailSend, sample(`{"to_id": 3, "subject": "...", "body": "..."}`))
	s.route(GET, "/mail/{id}", "mail", "مشاهده پیام", All, s.mailGet)
	s.route(POST, "/mail/{id}/archive", "mail", "بایگانی پیام", All, s.mailArchive)

	// internal org messenger
	s.route(GET, "/chat/peers", "chat", "کاربران و گروه‌های چت سازمان", All, s.chatPeers)
	s.route(POST, "/chat/groups", "chat", "ایجاد گروه چت سازمانی", TopMgmt, s.chatCreateGroup, sample(`{"name": "گروه فنی", "member_ids": [2, 3]}`))
	s.route(DELETE, "/chat/groups/{id}", "chat", "حذف گروه چت سازمانی", TopMgmt, s.chatDeleteGroup)
	s.route(GET, "/chat/groups/{id}/members", "chat", "اعضای گروه چت سازمانی", All, s.chatGroupMembers)
	s.route(POST, "/chat/groups/{id}/members", "chat", "افزودن عضو به گروه چت", TopMgmt, s.chatAddGroupMember)
	s.route(DELETE, "/chat/groups/{id}/members/{uid}", "chat", "حذف عضو از گروه چت", TopMgmt, s.chatRemoveGroupMember)
	s.route(GET, "/chat/messages", "chat", "پیام‌های چت دونفره یا گروهی", All, s.chatMessages, sample(`?type=dm&peer_id=2`))
	s.route(POST, "/chat/messages", "chat", "ارسال پیام در مسنجر داخلی", All, s.chatSend, sample(`{"type": "dm", "peer_id": 2, "body": "سلام"}`))
	s.route(PATCH, "/chat/messages/{id}", "chat", "ویرایش پیام در چت باکس", All, s.chatEditMessage)
	s.route(DELETE, "/chat/messages/{id}", "chat", "حذف پیام در چت باکس", All, s.chatDeleteMessage)

	// supervision
	s.route(GET, "/letters", "letters", "دفتر نامه‌ها", Staff, s.letterList, exports)
	s.route(POST, "/letters", "letters", "ارسال نامه", Staff, s.letterCreate, sample(`{"title": "...", "body": "...", "kind": "request"}`))
	s.route(GET, "/letters/{id}", "letters", "مشاهده نامه", Staff, s.letterGet)
	s.route(GET, "/letters/{id}/attachments", "letters", "پیوست‌های نامه", Staff, s.letterAttachments)
	s.route(POST, "/letters/{id}/attachments", "letters", "آپلود تصویر نامه", Staff, s.letterUpload)
	s.route(GET, "/letters/{id}/attachments/{aid}", "letters", "دریافت تصویر نامه", Staff, s.letterAttachmentFile)
	s.route(POST, "/letters/{id}/review", "letters", "بررسی نامه", []string{SA, OM, SV}, s.letterReview, sample(`{"status": "approved", "note": "..."}`))
	s.route(GET, "/reviews", "reviews", "بررسی سورس‌ها", []string{SA, OM, PM, SV, DEV}, s.reviewList, exports)
	s.route(POST, "/reviews", "reviews", "ارسال سورس برای بررسی", []string{SA, OM, PM, SV, DEV}, s.reviewCreate, sample(`{"title": "...", "repo_url": "https://git.example.com/repo", "branch": "feature/x", "task_key": "CRM-12"}`))
	s.route(POST, "/reviews/{id}/decide", "reviews", "نتیجه بررسی سورس", Reviewers, s.reviewDecide, sample(`{"status": "approved", "score": 5, "note": "..."}`))
	s.route(GET, "/followups", "followups", "اطلاع‌رسانی‌ها و پیگیری‌ها", []string{SA, OM, PM, SV, SUP, DEV}, s.followupList, exports)
	s.route(POST, "/followups", "followups", "اطلاع‌رسانی به مدیریت", []string{SA, OM, PM, SV, SUP, DEV}, s.followupCreate, sample(`{"title": "...", "severity": "high", "task_key": ""}`))
	s.route(GET, "/followups/{id}", "followups", "یادداشت‌های پیگیری", []string{SA, OM, PM, SV, SUP, DEV}, s.followupGet)
	s.route(POST, "/followups/{id}/notes", "followups", "ثبت پیگیری", []string{SA, OM, PM, SV, SUP, DEV}, s.followupNote, sample(`{"body": "...", "status": "in_progress"}`))

	// finance & satisfaction
	s.route(GET, "/satisfaction", "satisfaction", "رضایت‌مندی‌ها", []string{SA, OM, PM, SV, SUP, CUS}, s.satisfactionList, exports)
	s.route(POST, "/satisfaction", "satisfaction", "ثبت رضایت مشتری", []string{CUS}, s.satisfactionCreate, sample(`{"target_type": "ticket", "target_id": 1, "score": 5, "comment": ""}`))
	s.route(GET, "/payments", "finance", "واریزی‌ها", []string{SA, OM, CUS}, s.paymentList, exports)
	s.route(POST, "/payments", "finance", "ثبت واریزی", []string{SA, OM, CUS}, s.paymentCreate, sample(`{"amount": 50000000, "method": "transfer", "ref_no": "123456", "paid_on": "1405/09/15", "project_id": 1}`))
	s.route(POST, "/payments/{id}/decide", "finance", "تأیید/رد واریزی", FinanceMgr, s.paymentDecide, sample(`{"status": "confirmed"}`))

	// reports & audit
	s.route(GET, "/reports", "reports", "گزارش‌های مدیریتی", Reporters, s.reports, exports, sample(`?type=staff&from=1405/07/01&to=1405/09/30`))
	s.route(GET, "/audit", "system", "لاگ ممیزی دسته‌بندی‌شده", TopMgmt, s.auditLog, exports, sample(`?period=today&q=login`))
	s.route(GET, "/admin/api", "system", "فهرست API و سلامت سرویس", OnlySA, s.apiRoutes)
	s.route(GET, "/admin/api/health", "system", "زمانبندی و نتایج تست سلامت", OnlySA, s.apiHealthGet)
	s.route(POST, "/admin/api/health/config", "system", "تنظیم زمان تست سلامت", OnlySA, s.apiHealthSave, sample(`{"enabled": true, "interval_minutes": 60}`))
	s.route(POST, "/admin/api/health/run", "system", "اجرای فوری تست سلامت", OnlySA, s.apiHealthRun)
	s.route(GET, "/admin/llm", "system", "تنظیمات هوش مصنوعی", OnlySA, s.llmGet)
	s.route(POST, "/admin/llm", "system", "ذخیره کلید و مدل هوش مصنوعی", OnlySA, s.llmSave, sample(`{"api_key": "sk-...", "base_url": "https://api.gapgpt.ir/v1", "model": "gpt-4o-mini"}`))
	s.route(POST, "/admin/llm/clear-key", "system", "برداشتن کلید هوش مصنوعی", OnlySA, s.llmClearKey)
	s.route(POST, "/admin/llm/set-model", "system", "تغییر مدل هوش مصنوعی", OnlySA, s.llmSetModel, sample(`{"model": "gpt-4o-mini"}`))
	s.route(GET, "/admin/llm/models", "system", "فهرست مدل‌های موجود", OnlySA, s.llmModels)
	s.route(POST, "/admin/llm/test", "system", "تست اتصال به مدل", OnlySA, s.llmTest, sample(`{"api_key": "sk-...", "base_url": "https://api.gapgpt.ir/v1", "model": "gpt-4o-mini"}`))
	s.route(GET, "/admin/email", "system", "تنظیمات ایمیل و گزارش سه‌ساعته", OnlySA, s.emailAdminGet)
	s.route(POST, "/admin/email", "system", "ذخیره تنظیمات SMTP", OnlySA, s.emailAdminSave, sample(`{"host": "smtp.gmail.com", "port": "465", "user": "nextron.team@gmail.com", "pass": "app-password", "from": "nextron.team@gmail.com", "tls": "ssl", "report_email": "nextron.team@gmail.com"}`))
	s.route(POST, "/admin/email/test", "system", "ارسال ایمیل آزمایشی", OnlySA, s.emailAdminTest, sample(`{"to": "nextron.team@gmail.com"}`))
	s.route(POST, "/admin/email/report", "system", "ارسال فوری گزارش کاربران", OnlySA, s.emailAdminReport)

	// points & rewards
	s.route(GET, "/points", "points", "امتیاز و پاداش کارشناسان", Staff, s.pointsList, sample(`?page=1`))

	// agent
	s.route(POST, "/agent/suggest", "agent", "پیشنهاد راهکار ایجنت", All, s.agentSuggest, sample(`{"target_type": "task", "target_key": "CRM-3"}`))
	s.route(POST, "/agent/feedback", "agent", "پسند/عدم‌پسند و آموزش ایجنت", All, s.agentFeedback, sample(`{"suggestion_id": 1, "vote": -1, "comment": "با پاک کردن کش Redis حل شد"}`))
	s.route(GET, "/agent/history", "agent", "پیشنهادهای قبلی یک مورد", All, s.agentHistory)
	s.route(GET, "/agent/stats", "agent", "آمار و کیفیت ایجنت", []string{SA, OM}, s.agentStats)
	s.route(GET, "/agent/knowledge", "agent", "پایگاه دانش ایجنت", []string{SA, OM, SV}, s.knowledgeList, exports)
	s.route(POST, "/agent/knowledge", "agent", "افزودن دانش", []string{SA, OM, SV}, s.knowledgeSave, sample(`{"title": "...", "problem": "...", "solution": "...", "category": "پرداخت"}`))
	s.route(POST, "/agent/knowledge/upload", "agent", "بارگذاری فایل دانش", []string{SA, OM, SV}, s.knowledgeUpload)
	s.route(PATCH, "/agent/knowledge/{id}", "agent", "ویرایش دانش", []string{SA, OM, SV}, s.knowledgeSave)
	s.route(DELETE, "/agent/knowledge/{id}", "agent", "حذف دانش", OnlySA, s.knowledgeDelete)
}
