-- پاکسازی دادههای تستی قبل از استخراج نهایی
-- فقط ردیفها پاک میشوند؛ ساختار جدولها، ایندکسها و مهاجرتهای اعمالشده دستنخورده میمانند.
--
-- قبل از اجرا حتماً بکاپ بگیرید:
--   pg_dump -h 127.0.0.1 -U crm -d crm -Fc -f backup-before-clean.dump
-- یا:
--   docker compose exec -T db pg_dump -U crm -d crm -Fc > backup-before-clean.dump
--
-- اجرا:
--   docker compose stop app
--   docker compose exec -T db psql -U crm -d crm -f /dev/stdin < deploy/clean-test-data.sql
--   docker compose run --rm app -create-admin
--   docker compose start app
--
-- نکته: app_settings (تنظیمات ایجنت/پاداش) و schema_migrations عمداً نگه داشته میشوند.
-- برای پاک کردن تنظیمات هم خط app_settings را به لیست below اضافه کنید.

BEGIN;

TRUNCATE TABLE
  agent_feedback,
  agent_suggestions,
  audit_logs,
  code_reviews,
  followup_notes,
  followups,
  job_titles,
  knowledge,
  letters,
  mails,
  notifications,
  organizations,
  payments,
  projects,
  satisfaction,
  staff_points,
  staff_rewards,
  task_comments,
  task_history,
  task_referrals,
  tasks,
  ticket_messages,
  tickets,
  units,
  users
RESTART IDENTITY CASCADE;

COMMIT;
