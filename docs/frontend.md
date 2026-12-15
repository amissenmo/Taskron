# Frontend

Angular standalone components + Bootstrap 5 RTL + Bootstrap Icons + Chart.js. فونت Vazirmatn است و سمت راست پنل سایدبار قرار دارد.

## ساختار

- `src/app/app.routes.ts`: تمام مسیرها، lazy loading و محافظ مجوز `permGuard`.
- `src/app/core/`: سرویسهای API، احراز هویت، متا، نوتیفیکیشن و ناوبری.
  - `nav.ts`: تنها منبع منوها و `allowedSections(perms)`.
  - `api.service.ts`: `/api` prefix، تبدیل پارامترها و دانلود اکسل.
  - `auth.service.ts`: ذخیره توکن، بارگذاری کاربر و مجوزها.
- `src/app/layout/shell.*`: سایدبار قابل جمعشدن، هدربار، جستجو، مسیر صفحات، دکمه برگشت شناور و تغییر تم.
- `src/app/pages/`: صفحات داشبورد، تسکها، انبار تسک، کاربران، امتیازها، گزارشها و لاگها.
- `src/app/shared/ui.ts`: کامپوننتهای مشترک: جدول تسک، ستارهها، مودال، صفحهبندی، فیلد خطا و بارگذاری.
- `src/styles.scss': استایلهای سراسری، واکنشگرایی و تم روشن/تاریک.

## حالتها و الگوها

- سیگنالها (`signal`, `computed`) برای وضعیتهایی که درون callbackهای HTTP تغییر میکنند باید رندر شوند.
- تم با `data-theme` روی `html` و ذخیره در `localStorage` با کلید `crm.theme` مدیریت میشود.
- فیلترهای داشبورد با query params به صفحات هدف منتقل میشوند.
- تمام صفحات داخل `Shell` قرار دارند و مسیر کلیکپذیر بالای آنها از `url()` ساخته میشود.

## دستورات

```bash
cd frontend
npm install
npm start        # dev server with /api proxy to 127.0.0.1:8080
npm run build    # output: dist/frontend
```
