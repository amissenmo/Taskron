# Backend

زبان: Go. چارچوب HTTP: `chi/v5`. دیتابیس: PostgreSQL 16 با `pgxpool`. مهاجرتتها بهصورت embedded اجرا میشوند.

## ساختار

- `cmd/server/main.go`: نقطه ورود. گزینههای `-seed`, `-create-admin`, `-env`.
- `internal/app/server.go`: بارگذاری تنظیمات، ساخت Router، سیاست CORS و سرویسدهی فایلهای frontend در صورت وجود `web/`.
- `internal/app/routes.go`: تنها منبع تعریف endpointها. هر route نقشهای مجاز و نمونه بدنه را هم ثبت میکند تا در صفحه API نمایش داده شود.
- `internal/app/rbac.go`: نقشها، گروههای نقش و نگاشت `Perms(role)` به مجوزهای frontend.
- `internal/app/auth.go`: ورود، JWT،refresh، تغییر رمز، لاگ ممیزی و متادیتا.
- `internal/app/tasks.go`: ایجاد، ویرایش، جستجو، ارجاع، وضعیت، زیرتسک و امتیاز تسک.
- `internal/app/points.go`: امتیاز کارشناسان، آستانه پاداش و ثبت پاداش.
- `internal/app/org.go`: سازمانها، واحدها، کاربران و سمتهای قابل انتخاب.
- `internal/app/reports.go`:dashboard، گزارشها، روند ماهانه/سالانه و لاگ ممیزی.
- `internal/app/task_store.go`: انبار تسک برای نقشهای مدیریتی.
- `internal/app/agent.go`, `settings.go`: ایجنت، دانش سازمانی و تنظیمات GapGPT در زمان اجرا.
- `migrations/*.sql`:Change Schema بهصورت additive و یکبارهایی.

## الگوها

- احراز هویت: `Authorization: Bearer <access>`. توکنها `access` و `refresh` جداگانهاند.
- مجوز: هر endpoint نقشهای خود را در `routes.go` اعلام میکند و `allowed(u, roles)` در اجرا چک میشود.
- خطا: `FieldErr` برای خطاهای فیلدی، `Bad` برای درخواست نامعتبر، `ErrForbidden` و `ErrNotFound`.
- صفحهبندی: `?page=...&page_size=...` توسط تابع `page`.
- تاریخ: تاریخ Jalali در ورودی/خروجیها؛ تبدیل و اعتبارسنجی در `jalali.go`.
- لاگ: هر عملیات تغییردهنده، لاگ ممیزی مینویسد (`audit`).

## تست

```bash
cd backend
go test ./...
```
