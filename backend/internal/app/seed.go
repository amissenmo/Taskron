package app

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

const DemoPassword = "Demo@12345"

// Seed fills an empty database with a realistic demo organization. It refuses to run on a non-empty database.
func Seed(ctx context.Context, s *Server) error {
	var n int
	dbQueryRow(ctx, s.DB, `SELECT count(*) FROM users`).Scan(&n)
	if n > 0 {
		return fmt.Errorf("database is not empty; seed skipped")
	}
	rng := rand.New(rand.NewSource(14051209))
	pw := hashPassword(DemoPassword)
	exec := func(sql string, args ...any) {
		if _, err := dbExec(ctx, s.DB, sql, args...); err != nil {
			panic(fmt.Errorf("%s: %w", sql[:min(60, len(sql))], err))
		}
	}
	id := func(sql string, args ...any) int64 {
		var x int64
		if err := dbQueryRow(ctx, s.DB, sql, args...).Scan(&x); err != nil {
			panic(fmt.Errorf("%s: %w", sql[:min(60, len(sql))], err))
		}
		return x
	}
	org := id(`INSERT INTO organizations(name, seat_limit) VALUES ('شرکت نرم‌افزاری نمونه', 40)`)
	org2 := id(`INSERT INTO organizations(name, seat_limit) VALUES ('سازمان آزمایشی دوم', 10)`)
	uDev := id(`INSERT INTO units(org_id, name, kind, seat_limit) VALUES (?/*$1*/,'واحد توسعه نرم‌افزار','dev',15)`, org)
	uSup := id(`INSERT INTO units(org_id, name, kind, seat_limit) VALUES (?/*$1*/,'واحد پشتیبانی و عملیات','support',10)`, org)
	uQA := id(`INSERT INTO units(org_id, name, kind, seat_limit) VALUES (?/*$1*/,'واحد تضمین کیفیت','qa',5)`, org)
	id(`INSERT INTO units(org_id, name, kind, seat_limit) VALUES (?/*$1*/,'واحد فنی','dev',5)`, org2)

	user := func(username, name, role string, o, unit int64, title, company string) int64 {
		return id(`INSERT INTO users(username, password_hash, full_name, email, role, org_id, unit_id, job_title, company, phone)
			VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/,?/*$9*/,?/*$10*/)`, username, pw, name, username+"@example.com", role, nzID(o), nzID(unit), title, company, "0912000"+fmt.Sprintf("%04d", rng.Intn(9999)))
	}
	user("admin", "مدیر ارشد پلتفرم", SA, 0, 0, "مدیر فنی پلتفرم", "")
	om := user("orgmanager", "مهندس کامران احمدی", OM, org, 0, "مدیرعامل", "")
	pm := user("pm", "سمیرا رضایی", PM, org, uDev, "اسکرام مستر", "")
	pm2 := user("pm2", "بهزاد نوری", PM, org, uDev, "مدیر پروژه", "")
	sv := user("supervisor", "حسین مرادی", SV, org, uDev, "مدیر واحد توسعه", "")
	sv2 := user("supervisor2", "نرگس کریمی", SV, org, uSup, "مدیر واحد پشتیبانی", "")
	devs := []int64{
		user("dev", "علی محمدی", DEV, org, uDev, "برنامه‌نویس ارشد Go", ""),
		user("maryam", "مریم حسینی", DEV, org, uDev, "برنامه‌نویس Angular", ""),
		user("reza", "رضا کاظمی", DEV, org, uDev, "برنامه‌نویس بک‌اند", ""),
		user("sara", "سارا نیک‌نام", DEV, org, uQA, "مهندس تست", ""),
	}
	sups := []int64{
		user("support", "زهرا جعفری", SUP, org, uSup, "کارشناس پشتیبانی", ""),
		user("amir", "امیر قاسمی", SUP, org, uSup, "کارشناس عملیات", ""),
	}
	custs := []int64{
		user("customer", "شرکت پخش البرز (آقای صالحی)", CUS, org, 0, "مدیر فناوری", "پخش البرز"),
		user("customer2", "فروشگاه آنلاین دیجی‌کالا نمونه (خانم توکلی)", CUS, org, 0, "مدیر محصول", "فروشگاه نمونه"),
	}
	om2 := user("om2", "مدیر سازمان دوم", OM, org2, 0, "مدیر", "")
	proj := func(key, name string, mgr, cust int64, budget int64, unit int64) int64 {
		return id(`INSERT INTO projects(org_id, unit_id, key, name, description, methodology, manager_id, customer_id, budget, start_date, end_date, repo_url)
			VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,'scrum',?/*$6*/,?/*$7*/,?/*$8*/, DATE_SUB(CURRENT_DATE, INTERVAL 60 DAY), DATE_ADD(CURRENT_DATE, INTERVAL 90 DAY), ?/*$9*/)`, org, unit, key, name, "پروژه "+name, mgr, nzID(cust), budget, "https://git.example.com/"+key)
	}
	pCRM := proj("CRM", "سامانه CRM پخش البرز", pm, custs[0], 4_500_000_000, uDev)
	pSHOP := proj("SHOP", "فروشگاه آنلاین و درگاه پرداخت", pm2, custs[1], 3_200_000_000, uDev)
	pOPS := proj("OPS", "زیرساخت و عملیات داخلی", pm, 0, 0, uSup)

	type seedTask struct {
		project            int64
		title, cat, typ    string
		resolution         string
		status, prio       string
		assignee, creator  int64
		dueOffset, ageDays int
	}
	tasks := []seedTask{
		{pCRM, "خطای ۵۰۰ هنگام ورود با کد ملی", "ورود", "bug", "علت: نرمال نبودن ارقام فارسی در کد ملی. تابع تبدیل ارقام فارسی/عربی به انگلیسی قبل از جستجو اضافه شد و ایندکس unique روی ستون نرمال‌شده گذاشتیم.", "done", "critical", devs[0], custs[0], -20, 40},
		{pCRM, "کندی گزارش فروش ماهانه", "گزارش", "improvement", "کوئری N+1 بود. با select_related و یک ایندکس ترکیبی روی (customer_id, created_at) زمان از ۱۲ ثانیه به ۴۰۰ میلی‌ثانیه رسید.", "done", "high", devs[2], pm, -10, 35},
		{pCRM, "عدم ارسال پیامک تأیید سفارش", "پیامک", "bug", "توکن پنل پیامک منقضی شده بود. توکن تمدید شد و برای انقضا هشدار خودکار ۷ روزه در مانیتورینگ گذاشتیم.", "done", "high", sups[0], custs[0], -5, 25},
		{pCRM, "افزودن خروجی اکسل به لیست مشتریان", "گزارش", "feature", "", "in_progress", "medium", devs[1], pm, 5, 10},
		{pCRM, "خطای ورود کاربران بعد از تغییر رمز", "ورود", "bug", "", "todo", "high", devs[0], custs[0], 2, 3},
		{pCRM, "درخواست داشبورد مدیریتی برای مدیر فروش", "داشبورد", "request", "", "new", "medium", 0, custs[0], 15, 1},
		{pSHOP, "تراکنش موفق ولی سفارش ثبت نمی‌شود", "پرداخت", "bug", "callback درگاه قبل از commit تراکنش دیتابیس می‌رسید. ثبت سفارش را idempotent کردیم و verify را در صف با retry انجام دادیم.", "done", "critical", devs[2], custs[1], -15, 30},
		{pSHOP, "دوبار کسر شدن مبلغ از کارت مشتری", "پرداخت", "bug", "دکمه پرداخت دوبار کلیک می‌شد. دکمه پس از کلیک غیرفعال شد و کلید idempotency به درخواست درگاه اضافه شد؛ مبلغ اضافه ظرف ۷۲ ساعت برگشت خورد.", "done", "critical", devs[2], custs[1], -8, 20},
		{pSHOP, "عدم نمایش تصاویر محصولات در موبایل", "رابط کاربری", "bug", "", "review", "medium", devs[1], pm2, -1, 6},
		{pSHOP, "خطای تایم‌اوت درگاه پرداخت در ساعات شلوغ", "پرداخت", "bug", "", "in_progress", "critical", devs[0], custs[1], -2, 4},
		{pSHOP, "پیاده‌سازی کد تخفیف", "فروش", "feature", "", "todo", "medium", devs[1], pm2, 12, 5},
		{pOPS, "پر شدن دیسک سرور لاگ", "زیرساخت", "support", "logrotate تنظیم نبود. چرخش روزانه با نگهداری ۱۴ روز و فشرده‌سازی فعال شد و هشدار ۸۰٪ دیسک در مانیتورینگ گذاشتیم.", "done", "high", sups[1], sv2, -30, 45},
		{pOPS, "تمدید گواهی SSL دامنه اصلی", "زیرساخت", "support", "certbot با تایمر systemd برای تمدید خودکار تنظیم شد؛ تست با certbot renew --dry-run.", "done", "medium", sups[1], sv2, -12, 28},
		{pOPS, "بکاپ روزانه دیتابیس روی سرور دوم", "زیرساخت", "task", "", "in_progress", "high", sups[1], pm, 3, 8},
	}
	keys := map[int]string{}
	nextTaskKey := func(projectID int64) (string, error) {
		tx, err := s.DB.BeginTx(ctx, nil)
		if err != nil {
			return "", err
		}
		defer tx.Rollback()
		if _, err := dbExec(ctx, tx, `UPDATE projects SET task_counter=task_counter+1 WHERE id=?/*$1*/`, projectID); err != nil {
			return "", err
		}
		var projectKey string
		var counter int
		if err := dbQueryRow(ctx, tx, `SELECT key, task_counter FROM projects WHERE id=?/*$1*/`, projectID).Scan(&projectKey, &counter); err != nil {
			return "", err
		}
		if err := tx.Commit(); err != nil {
			return "", err
		}
		return fmt.Sprintf("%s-%d", projectKey, counter), nil
	}
	for i, t := range tasks {
		key, err := nextTaskKey(t.project)
		if err != nil {
			return err
		}
		created := time.Now().AddDate(0, 0, -t.ageDays)
		src := "internal"
		for _, c := range custs {
			if c == t.creator {
				src = "customer"
			}
		}
		var holder any = sv
		if t.assignee != 0 {
			holder = t.assignee
		}
		var completed any
		if t.status == "done" {
			completed = created.AddDate(0, 0, 3)
		}
		tid := id(`INSERT INTO tasks(org_id, project_id, key, title, description, type, category, status, priority, source, creator_id, assignee_id, current_holder_id, due_date, estimate_hours, spent_hours, resolution, created_at, updated_at, completed_at, search_text)
			VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/,?/*$9*/,?/*$10*/,?/*$11*/,?/*$12*/,?/*$13*/,?/*$14*/,?/*$15*/,?/*$16*/,?/*$17*/,?/*$18*/,?/*$19*/,?/*$20*/,'')`,
			org, t.project, key, t.title, "شرح: "+t.title+". جزئیات در پیوست و گفتگو.", t.typ, t.cat, t.status, t.prio, src, t.creator, nzID(t.assignee), holder,
			time.Now().AddDate(0, 0, t.dueOffset), 8+rng.Intn(16), float64(rng.Intn(20)), t.resolution, created, created, completed)
		keys[i] = key
		s.reindexTask(ctx, tid)
		exec(`INSERT INTO task_history(task_id, user_id, field, new_value, created_at) VALUES (?/*$1*/,?/*$2*/,'ایجاد',?/*$3*/,?/*$4*/)`, tid, t.creator, t.title, created)
		if src == "customer" {
			exec(`INSERT INTO task_referrals(task_id, from_user, to_user, note, created_at) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,'درخواست مشتری به ناظر',?/*$4*/)`, tid, t.creator, sv, created)
			if t.assignee != 0 {
				exec(`INSERT INTO task_referrals(task_id, from_user, to_user, note, created_at) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,'ارجاع به کارشناس مربوط',?/*$4*/)`, tid, sv, t.assignee, created.Add(3*time.Hour))
			}
		}
		if t.status == "done" {
			s.learnFromTask(ctx, tid)
		}
		if i%3 == 0 {
			exec(`INSERT INTO task_comments(task_id, author_id, body, created_at) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/)`, tid, sv, "لطفاً تا پایان هفته وضعیت را به‌روز کنید.", created.Add(24*time.Hour))
		}
	}
	// subtasks
	sub := func(parentIdx int, title string, assignee int64, status string) {
		var pid, project int64
		var pkey string
		dbQueryRow(ctx, s.DB, `SELECT id, project_id, `+"`key`"+` FROM tasks WHERE `+"`key`"+`=?/*$1*/`, keys[parentIdx]).Scan(&pid, &project, &pkey)
		var existing int
		dbQueryRow(ctx, s.DB, `SELECT count(*) FROM tasks WHERE parent_id=?/*$1*/`, pid).Scan(&existing)
		taskKey := subtaskKey(pkey, existing+1)
		tid := id(`INSERT INTO tasks(org_id, project_id, parent_id, key, title, type, status, priority, creator_id, assignee_id, current_holder_id, search_text)
			VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,'task',?/*$6*/,'medium',?/*$7*/,?/*$7*/,?/*$7*/,'')`, org, project, pid, taskKey, title, status, assignee)
		s.reindexTask(ctx, tid)
	}
	sub(3, "طراحی قالب رسمی فایل اکسل", devs[1], "done")
	sub(3, "API خروجی با فیلترها", devs[2], "in_progress")
	sub(9, "افزایش timeout و retry برای verify", devs[0], "in_progress")
	sub(9, "تست بار با ۵۰۰ تراکنش همزمان", devs[3], "todo")
	sub(13, "اسکریپت pg_dump و انتقال با rsync", sups[1], "done")

	// tickets
	ticket := func(cust int64, subject, body, cat, prio, status string, assignee int64, res string, age int, score int) {
		created := time.Now().AddDate(0, 0, -age)
		tid := id(`INSERT INTO tickets(org_id, number, customer_id, subject, body, category, priority, status, assignee_id, resolution, created_at, updated_at,
			first_response_at, closed_at, search_text) VALUES (?/*$1*/,CONCAT('TMP-', UUID()),?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/,?/*$9*/,?/*$10*/,?/*$10*/, ?/*$10*/ + INTERVAL 2 HOUR,
			CASE WHEN ?/*$7*/='closed' THEN ?/*$10*/ + INTERVAL 1 DAY END, ?/*$11*/)`, org, cust, subject, body, cat, prio, status, nzID(assignee), res, created, NormalizeFA(subject+" "+cat+" "+body))
		y, _, _ := ToJalali(created)
		exec(`UPDATE tickets SET number=?/*$2*/ WHERE id=?/*$1*/`, tid, fmt.Sprintf("TK-%d-%05d", y, tid))
		exec(`INSERT INTO ticket_messages(ticket_id, author_id, body, created_at) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/)`, tid, cust, body, created)
		if assignee != 0 {
			exec(`INSERT INTO ticket_messages(ticket_id, author_id, body, created_at) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/)`, tid, assignee, "سلام، درخواست شما بررسی شد. "+res, created.Add(2*time.Hour))
			exec(`INSERT INTO ticket_messages(ticket_id, author_id, body, internal, created_at) VALUES (?/*$1*/,?/*$2*/,'یادداشت داخلی: لاگ سرور بررسی شد.',TRUE,?/*$3*/)`, tid, assignee, created.Add(time.Hour))
		}
		if status == "closed" {
			s.learnFromTicket(ctx, tid)
			if score > 0 {
				exec(`INSERT INTO satisfaction(org_id, customer_id, target_type, target_id, staff_id, score, comment, created_at) VALUES (?/*$1*/,?/*$2*/,'ticket',?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/)`,
					org, cust, tid, nzID(assignee), score, map[bool]string{true: "پاسخ سریع و دقیق بود.", false: "زمان پاسخ طولانی بود."}[score >= 4], created.Add(26*time.Hour))
			}
		}
	}
	ticket(custs[0], "پیامک کد تأیید نمی‌رسد", "از صبح امروز مشتریان پیامک کد ورود دریافت نمی‌کنند.", "پیامک", "high", "closed", sups[0], "اعتبار پنل پیامک تمام شده بود؛ شارژ شد و هشدار کم شدن اعتبار فعال شد.", 18, 5)
	ticket(custs[1], "درگاه پرداخت خطای ۴۰۳ می‌دهد", "هنگام پرداخت خطای 403 از درگاه دریافت می‌شود.", "پرداخت", "critical", "closed", sups[0], "IP سرور جدید در پنل درگاه بانک ثبت نشده بود؛ IP ثبت و مشکل حل شد.", 12, 4)
	ticket(custs[1], "گزارش فروش امروز خالی است", "گزارش فروش روزانه هیچ ردیفی نشان نمی‌دهد.", "گزارش", "medium", "closed", sups[1], "منطقه زمانی سرور UTC بود و فیلتر روز اشتباه می‌شد؛ تایم‌زون Asia/Tehran تنظیم شد.", 9, 3)
	ticket(custs[0], "عدم امکان ورود کارمندان جدید", "کارمندان جدید پیام نام کاربری نادرست می‌گیرند.", "ورود", "high", "answered", sups[0], "در حال بررسی تنظیمات LDAP هستیم.", 2, 0)
	ticket(custs[1], "درخواست افزودن روش ارسال پیک", "لطفاً روش ارسال با پیک موتوری اضافه شود.", "فروش", "low", "open", 0, "", 1, 0)
	ticket(custs[0], "کندی شدید سامانه در ساعت ۱۰ صبح", "هر روز حدود ساعت ۱۰ سامانه کند می‌شود.", "کارایی", "high", "in_progress", sups[1], "", 1, 0)

	// manual knowledge
	exec(`INSERT INTO knowledge(org_id, title, problem, solution, category, source_type, author_id, likes, search_text) VALUES
		(NULL,'خطای CORS پس از انتقال به دامنه جدید','درخواست‌های فرانت با خطای CORS رد می‌شوند.','دامنه جدید را در CORS_ORIGINS فایل .env اضافه کنید و سرویس را ری‌استارت کنید. در nginx هدر Access-Control را دوبار نگذارید.','زیرساخت','manual',NULL,3,?/*$1*/),
		(?/*$2*/,'کند شدن کوئری‌ها پس از رشد جدول','گزارش‌ها با رشد داده کند شده‌اند.','EXPLAIN ANALYZE بگیرید، ایندکس ترکیبی متناسب با WHERE و ORDER BY بسازید و VACUUM ANALYZE اجرا کنید؛ برای گزارش‌های سنگین از صفحه‌بندی استفاده کنید.','کارایی','manual',?/*$3*/,2,?/*$4*/)`,
		NormalizeFA("خطای CORS پس از انتقال به دامنه جدید زیرساخت درخواست فرانت CORS_ORIGINS nginx"), org, sv, NormalizeFA("کند شدن کوئری کارایی گزارش ایندکس EXPLAIN VACUUM"))
	// a second organization keeps its own knowledge, separate from the first one
	exec(`INSERT INTO knowledge(org_id, title, problem, solution, category, source_type, author_id, likes, search_text) VALUES
		(?/*$1*/,'اتصال VPN دفتر دوم قطع می‌شود','کاربران دفتر دوم هر چند ساعت از VPN بیرون می‌افتند.','زمان اجاره کلید (rekey) را در تنظیمات سرور افزایش دهید و MTU را روی ۱۳۸۰ بگذارید؛ مشکل ناپایداری خط حل شد.','زیرساخت','manual',?/*$2*/,1,?/*$3*/)`,
		org2, om2, NormalizeFA("اتصال VPN دفتر دوم زیرساخت ناپایدار MTU"))

	// letters, reviews, followups
	y, _, _ := ToJalali(time.Now())
	for i, l := range []struct {
		title, kind, status string
		from                int64
	}{{"درخواست مرخصی سه‌روزه", "request", "approved", devs[1]}, {"گزارش عملکرد ماهانه واحد پشتیبانی", "report", "submitted", sups[0]},
		{"درخواست خرید لایسنس IDE", "request", "under_review", devs[0]}, {"پیش‌نویس قرارداد پشتیبانی سالانه", "contract", "returned", pm}} {
		lid := id(`INSERT INTO letters(org_id, number, title, body, kind, from_id, reviewer_id, status, review_note, created_at) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/,?/*$9*/, DATE_SUB(NOW(), INTERVAL ?/*$10*/ DAY))`,
			org, fmt.Sprintf("%d/ن/%05d", y, i+1), l.title, "با سلام و احترام، "+l.title+" به پیوست تقدیم می‌شود.", l.kind, l.from, sv, l.status,
			map[string]string{"approved": "موافقت شد.", "returned": "بند ۴ اصلاح شود."}[l.status], 6-i)
		_ = lid
	}
	for _, rv := range []struct {
		title, status string
		by            int64
		score         any
	}{{"ماژول خروجی اکسل", "pending", devs[1], nil}, {"اصلاح callback درگاه", "approved", devs[2], 5}, {"احراز هویت دومرحله‌ای", "changes_requested", devs[0], 3}} {
		exec(`INSERT INTO code_reviews(org_id, project_id, submitter_id, title, repo_url, branch, status, score, reviewer_id, review_note) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/,?/*$8*/,?/*$9*/,?/*$10*/)`,
			org, pCRM, rv.by, rv.title, "https://git.example.com/CRM", "feature/"+fmt.Sprint(rng.Intn(900)+100), rv.status, rv.score, map[bool]any{true: nil, false: sv}[rv.status == "pending"],
			map[string]string{"approved": "کد تمیز و تست‌ها کامل است.", "changes_requested": "مدیریت خطا و تست واحد اضافه شود."}[rv.status])
	}
	exec(`INSERT INTO followups(org_id, title, body, severity, status, created_by, assigned_to, due_date) VALUES
		(?/*$1*/,'تأخیر مکرر در تسک‌های درگاه پرداخت','دو تسک بحرانی پروژه فروشگاه از ددلاین گذشته است. نیاز به تصمیم مدیریت برای نیروی اضافه.','critical','open',?/*$2*/,?/*$3*/, DATE_ADD(CURRENT_DATE, INTERVAL 2 DAY)),
		(?/*$1*/,'نارضایتی مشتری پخش البرز از زمان پاسخ','میانگین زمان اولین پاسخ تیکت‌ها بیش از ۴ ساعت شده است.','high','in_progress',?/*$4*/,?/*$3*/, DATE_ADD(CURRENT_DATE, INTERVAL 5 DAY))`, org, sv, om, sv2)

	// payments
	for i, p := range []struct {
		cust, proj int64
		amount     int64
		status     string
		age        int
	}{{custs[0], pCRM, 1_500_000_000, "confirmed", 60}, {custs[0], pCRM, 1_000_000_000, "confirmed", 25}, {custs[1], pSHOP, 800_000_000, "confirmed", 40},
		{custs[1], pSHOP, 600_000_000, "pending", 2}, {custs[0], pCRM, 450_000_000, "pending", 1}} {
		exec(`INSERT INTO payments(org_id, customer_id, project_id, amount, method, ref_no, paid_on, status, recorded_by, confirmed_by, confirmed_at)
			VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,'transfer',?/*$5*/, DATE_SUB(CURRENT_DATE, INTERVAL ?/*$6*/ DAY), ?/*$7*/, ?/*$2*/, CASE WHEN ?/*$7*/='confirmed' THEN ?/*$8*/ END, CASE WHEN ?/*$7*/='confirmed' THEN now() END)`,
			org, p.cust, p.proj, p.amount, fmt.Sprintf("%d%06d", 14, 100000+i*7919), p.age, p.status, om)
	}
	exec(`INSERT INTO satisfaction(org_id, customer_id, target_type, target_id, staff_id, score, comment) VALUES (?/*$1*/,?/*$2*/,'project',?/*$3*/,?/*$4*/,4,'روند پروژه خوب است ولی گزارش هفتگی دیر می‌رسد.')`, org, custs[0], pCRM, pm)

	// expert scoring: the manager gives points per task; passing the threshold unlocks a reward
	point := func(user int64, taskKey string, pts int, note string) {
		var tid any
		var x int64
		if dbQueryRow(ctx, s.DB, `SELECT id FROM tasks WHERE key=?/*$1*/`, taskKey).Scan(&x) == nil {
			tid = x
		}
		exec(`INSERT INTO staff_points(org_id, user_id, task_id, task_key, points, note, awarded_by) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/)`,
			org, user, tid, taskKey, pts, note, pm)
	}
	point(devs[0], keys[0], 20, "رفع خطای ورود با کد ملی در کمتر از یک روز")
	point(devs[2], keys[1], 25, "بهینه‌سازی گزارش از ۱۲ ثانیه به ۴۰۰ میلی‌ثانیه")
	point(devs[2], keys[6], 25, "ثبت idempotent سفارش و حذف خطای تراکنش")
	point(devs[2], keys[7], 20, "جلوگیری از کسر دوباره مبلغ و پیگیری بازگشت وجه")
	point(devs[2], "", 35, "همکاری در رفع اضطراری اختلال درگاه در ساعات شلوغ")
	point(sups[0], keys[2], 30, "رفع سریع مشکل پیامک مشتری")
	point(sups[1], keys[11], 20, "مدیریت فضای دیسک و راه‌اندازی هشدار مانیتورینگ")
	point(sups[1], keys[12], 15, "تمدید خودکار گواهی SSL")
	exec(`INSERT INTO staff_rewards(org_id, user_id, title, amount, note, created_by)
		VALUES (?/*$1*/,?/*$2*/,'پاداش عملکرد فصل',?/*$3*/,'امتیاز بالاتر از حد تعیین‌شده در ارزیابی تسک‌ها',?/*$4*/)`, org, devs[2], 20_000_000, om)

	// audit history spread over the last weeks (for the categorized audit page)
	acts := []struct{ cat, action, user, role string }{{"auth", "ورود", "pm", PM}, {"auth", "ورود", "dev", DEV}, {"task", "ایجاد تسک", "pm", PM},
		{"task", "تغییر وضعیت تسک", "dev", DEV}, {"ticket", "ثبت تیکت", "customer", CUS}, {"export", "خروجی اکسل", "orgmanager", OM},
		{"auth", "ورود ناموفق", "unknown", ""}, {"finance", "ثبت واریزی", "customer2", CUS}, {"agent", "پیشنهاد راهکار ایجنت", "maryam", DEV}, {"user", "ایجاد کاربر", "admin", SA}}
	for d := 0; d < 21; d++ {
		for k := 0; k < 3+rng.Intn(6); k++ {
			a := acts[rng.Intn(len(acts))]
			at := time.Now().AddDate(0, 0, -d).Add(-time.Duration(rng.Intn(10*3600)) * time.Second)
			exec(`INSERT INTO audit_logs(username, role, org_id, action, category, ip, method, path, created_at) VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,'POST','/api/...',?/*$7*/)`,
				a.user, a.role, org, a.action, a.cat, fmt.Sprintf("185.12.%d.%d", rng.Intn(255), rng.Intn(255)), at)
		}
	}
	notify := func(u int64, t, l string) { s.notify(ctx, u, t, l) }
	notify(sv, "درخواست جدید مشتری: درخواست داشبورد مدیریتی برای مدیر فروش", "/tasks/"+keys[5])
	notify(devs[0], "تسک "+keys[4]+" به شما محول شد", "/tasks/"+keys[4])
	notify(om, "دو واریزی در انتظار تأیید است", "/payments")
	_ = pm2
	_ = sv2
	return nil
}
