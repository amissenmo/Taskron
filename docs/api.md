# API

پایه آدرس: `/api`. تمام درخواستها بهجز `/auth/login`, `/auth/refresh` و `/health` نیاز به توکن دارند.

## گروهها

| گروه | مسیرهای نمونه | توضیح |
| --- | --- | --- |
| auth | `/auth/login`, `/auth/me`, `/auth/password` | ورود، اطلاعات کاربر، تغییر رمز |
| system | `/meta`, `/dashboard`, `/counters`, `/audit`, `/admin/api` | تنظیمات و وضعیت سیستم |
| users | `/users`, `/job-titles`, `/people` | کاربران و سمتها |
| tasks | `/tasks`, `/task-store`, `/tasks/{key}/refer`, `/tasks/{key}/resolution`, `/tasks/{key}/attachments` | تسکها، ارجاع، راه‌حل و فایل پیوست |
| projects | `/projects`, `/projects/{id}/board` | پروژهها و برد کانبان |
| tickets | `/tickets`, `/mail` | پشتیبانی و پیامها |
| supervision | `/letters`, `/reviews`, `/followups`, `/satisfaction` | نظارت |
| finance | `/payments`, `/reports` | مالی و گزارشها |
| points | `/points`, `/rewards` | امتیاز و پاداش کارشناسان |
| agent | `/agent/suggest`, `/agent/knowledge`, `/agent/knowledge/upload` | ایجنت و دانش |

## سازمان و واحد

| متد | مسیر | نقش | توضیح |
| --- | --- | --- | --- |
| GET | `/orgs` | مدیر ارشد | فهرست سازمانها |
| POST | `/orgs` | مدیر ارشد | ایجاد سازمان |
| PATCH | `/orgs/{id}` | مدیر ارشد | ویرایش نام و سقف کاربران |
| DELETE | `/orgs/{id}` | مدیر ارشد | حذف سازمان (فقط اگر کاربر فعال، واحد یا تسک باز نداشته باشد) |
| GET | `/units` | مدیریت | فهرست واحدها |
| POST | `/units` | مدیریت | ایجاد واحد (`kind` هر متن دلخواهی را می‌پذیرد) |
| PATCH | `/units/{id}` | مدیریت | ویرایش واحد |
| DELETE | `/units/{id}` | مدیریت | حذف واحد (فقط اگر عضو فعال نداشته باشد) |

## فایل پیوست تسک

| متد | مسیر | توضیح |
| --- | --- | --- |
| GET | `/tasks/{key}/attachments` | فهرست فایلهای پیوست |
| POST | `/tasks/{key}/attachments` | بارگذاری فایل (multipart: `file`, `kind=task|resolution`) |
| GET | `/tasks/{key}/attachments/{id}` | دریافت فایل |
| DELETE | `/tasks/{key}/attachments/{id}` | حذف فایل (بارگذار، مسئول تسک یا مدیران) |

حداکثر حجم هر فایل ۱۰ مگابایت است. فایلها در پوشه داده (`DATA_DIR/uploads`) نگهداری و با حذف تسک یا فایل پاک می‌شوند.

## راه‌حل تسک

| متد | مسیر | توضیح |
| --- | --- | --- |
| PATCH | `/tasks/{key}/resolution` | ذخیره راه‌حل و زمان صرف‌شده برای مدیران، مسئول تسک یا کاربر فعلیِ تسک |

## تخلیه کامل تسک

| متد | مسیر | دسترسی | توضیح |
| --- | --- | --- | --- |
| DELETE | `/tasks/{key}` | مدیر ارشد | حذف تسک با همه زیرتسک‌ها و فایل‌های پیوست |
| DELETE | `/tasks/{key}` | مدیران و سازنده | فقط اگر تسک هیچ زیرتسک، فایل یا گفت‌وگویی نداشته باشد |

مدیر ارشد می‌تواند تسک را در هر مرحله‌ای برای همیشه پاک کند. با این کار زیرتسک‌ها،
گفت‌وگوها، تاریخچه، ارجاع‌ها و ردیف‌های فایل (`CASCADE`) حذف می‌شوند و فایل‌های روی دیسک
هم پاک می‌شوند. تیکت، بررسی سورس، پیگیری و امتیازهای ثبت‌شده حذف نمی‌شوند و فقط ارجاعشان
به تسک `NULL` می‌شود.

سایر نقش‌ها فقط تسکی را می‌توانند حذف کنند که هیچ کاری روی آن ثبت نشده باشد؛ در غیر این
صورت پیام راهنما می‌گیرند.

## پایش سلامت API (فقط مدیر ارشد)

| متد | مسیر | توضیح |
| --- | --- | --- |
| GET | `/admin/api/health` | زمانبندی و نتایج آخرین تست |
| POST | `/admin/api/health/config` | ذخیره زمانبندی (`enabled`, `interval_minutes`) |
| POST | `/admin/api/health/run` | اجرای فوری تست |

## الگوی درخواست

```bash
curl -X POST http://127.0.0.1:8080/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"..."}'

curl http://127.0.0.1:8080/api/tasks \
  -H 'Authorization: Bearer <access>'
```

## فهرست زنده

مدیر ارشد در صفحه «API و تست سرویسها» فهرست کامل routeها، نقشهای مجاز، نمونه بدنه و وضعیت سلامت سرویس را میبیند. این فهرست مستقیماً از `routes.go` ساخته میشود.
