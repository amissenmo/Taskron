# Database

PostgreSQL 16. هر مهاجرت فقط یکبار اجرا میشود و نام آن در `schema_migrations` ثبت میگردد. ترتیب مهاجرت بر اساس نام فایل است.

## مهاجرتها

- `001_init.sql`: ساخت تمام جدولها: سازمانها، واحدها، کاربران، پروژهها، تسکها، ارجاعها، تیکتها، ایمیلها، نامهها، بررسی سورس، پیگیریها، رضایت، مالی و لاگها.
- `002_platform.sql`: جدول `app_settings`، `staff_points` و `staff_rewards`برای تنظیمات ایجنت و امتیاز/پاداش.
- `003_workspace_updates.sql`: ستون `rating` و `rated_by` روی تسکها و جدول `job_titles`برای انتخاب سمتها.
- `004_task_rating_points.sql`: ستون `points_awarded` روی تسکها برای ثبت یکباره امتیاز ستاره.
- `005_api_health.sql`: جدول `api_health_checks` و `api_health_config` برای زمانبندی و نتایج تست سلامت API.
- `006_task_attachments.sql`: جدول `task_attachments` برای فایلهای پیوست تسک و راه‌حل، و ستون `sub_description` برای توضیحات هر زیرتسک.

همه مهاجرت‌ها **افزایشی** هستند (`CREATE TABLE IF NOT EXISTS` و `ADD COLUMN IF NOT EXISTS`) و هیچ `DROP` یا `TRUNCATE` ندارند؛ بنابراین داده‌های موجود با به‌روزرسانی پروژه حفظ می‌شوند.

## جداول اصلی

- `organizations`, `units`, `users`: ساختار سازمانی و کاربران. مقدار `users.role` یکی از هفت نقش است.
- `projects`, `tasks`, `task_referrals`, `task_comments`, `task_history`: هسته کاری. ارجاع، وضعیت، زیرتسک و تاریخ تغییرات در همین جداولاند.
- `tickets`, `mails`, `letters`, `code_reviews`, `followups`, `satisfaction`: نظارت و ارتباط با مشتری.
- `payments`: واریزیها و تأیید آنها.
- `knowledge`, `agent_suggestions`, `agent_feedback`: پایگاه دانش ایجنت، به تفکیک سازمان.
- `staff_points`, `staff_rewards`, `job_titles`: امتیازدهی و سمتهای قابل انتخاب.
- `audit_logs`, `notifications`: لاگ امنیتی و اعلانهای کاربران.

## نکات

- ستون `tasks.search_text` نرمالشده است و ایندExpression trgm و tsvector دارد.
- اکثر FOREIGN KEYها `ON DELETE SET NULL`اند تا حذف کاربر، تاریخچه را پاک نکند.
- تمام timestampsها با timezone `Asia/Tehran` ذخیره میشوند.
