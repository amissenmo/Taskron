# اجرای لوکال بدون Docker

## پیشنیازها

- Go 1.26 یا بالاتر (`go.mod` روی 1.26.0 است و Docker از `golang:1.26-alpine` استفاده میکند)
- Node 22 یا بالاتر (ساخت روی Node 22.23.4 تست شده و Docker از `node:22-alpine` استفاده میکند)
- PostgreSQL 16

## ۱. دیتابیس

یک دیتابیس خالی بسازید و مقدار `DATABASE_URL` را تنظیم کنید:

```bash
export DATABASE_URL='postgres://crm:PASSWORD@127.0.0.1:5432/crm?sslmode=disable'
```

برای دادههای نمونه، هنگام اولین اجرا از `-seed` استفاده کنید. رمز پیشفرض کاربران نمونه همان است که در `backend/internal/app/seed.go` و `README_FA.md` آمده است؛ مثلاً با نام کاربری `admin` وارد شوید.

## ۲. Backend

```bash
cd backend
go run ./cmd/server -env ../.env -seed
```

سرویس روی `http://127.0.0.1:8080` گوش میدهد. بدون `-seed`، مهاجرتتها اجرا میشوند ولی داده نمونهای وارد نمیشود.

## ۳. Frontend

```bash
cd frontend
npm install
npm start
```

Angular Dev Server روی `http://localhost:4200` است و `/api` را به `127.0.0.1:8080` پراکسی میکند. از آدرس `localhost:4200` استفاده کنید؛ سرور 개발 روی IPv6 لوکال گوش میدهد و `127.0.0.1:4200` ممکن است باز نشود.

اگر هنگام ورود پیام «ارتباط با سرور برقرار نشد» دیدید، یعنی بکاند روی پورت 8080 در حال اجرا نیست. ابتدا مرحله ۲ را دوباره اجرا و پنجره ترمینال بکاند را باز نگه دارید، سپس لاگین را امتحان کنید.

## ۴. تست و ساخت

```bash
cd backend && go test ./...
cd frontend && npm run build
```

خروجی ساخت frontend در `frontend/dist/frontend` قرار میگیرد.
