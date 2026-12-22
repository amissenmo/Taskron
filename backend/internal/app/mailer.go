package app

// Outgoing email over SMTP, per-letter email details for the platform owner,
// and the scheduled every-three-hours user report sent to nextron.team@gmail.com.

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"mime"
	"net"
	"net/http"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	settingSMTPHost    = "smtp_host"
	settingSMTPPort    = "smtp_port"
	settingSMTPUser    = "smtp_user"
	settingSMTPPass    = "smtp_pass"
	settingSMTPFrom    = "smtp_from"
	settingSMTPTLS     = "smtp_tls"
	settingReportEmail = "report_email"
	settingReportLast  = "report_last_sent"
	defaultReportEmail = "nextron.team@gmail.com"
	reportInterval     = 3 * time.Hour
)

type emailSettings struct {
	Host, Port, User, Pass, From, TLS, ReportTo string
}

func (c emailSettings) configured() bool {
	return strings.TrimSpace(c.Host) != "" && strings.TrimSpace(c.From) != ""
}

func (s *Server) settingOrEnv(ctx context.Context, key, envKey, def string) string {
	if v := strings.TrimSpace(s.settingGet(ctx, key, "")); v != "" {
		return v
	}
	if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
		return v
	}
	return def
}

// emailCfg resolves the effective SMTP configuration: settings saved by the
// super admin win, environment variables (SMTP_HOST, SMTP_PORT, SMTP_USER,
// SMTP_PASS, SMTP_FROM, SMTP_TLS, REPORT_EMAIL) are the fallback defaults.
func (s *Server) emailCfg(ctx context.Context) emailSettings {
	c := emailSettings{
		Host:     s.settingOrEnv(ctx, settingSMTPHost, "SMTP_HOST", ""),
		Port:     s.settingOrEnv(ctx, settingSMTPPort, "SMTP_PORT", ""),
		User:     s.settingOrEnv(ctx, settingSMTPUser, "SMTP_USER", ""),
		Pass:     s.settingOrEnv(ctx, settingSMTPPass, "SMTP_PASS", ""),
		From:     s.settingOrEnv(ctx, settingSMTPFrom, "SMTP_FROM", ""),
		TLS:      strings.ToLower(s.settingOrEnv(ctx, settingSMTPTLS, "SMTP_TLS", "")),
		ReportTo: s.settingOrEnv(ctx, settingReportEmail, "REPORT_EMAIL", defaultReportEmail),
	}
	if c.TLS == "" {
		switch strings.ToLower(strings.TrimSpace(os.Getenv("SMTP_SECURE"))) {
		case "ssl", "tls", "true", "1":
			c.TLS = "ssl"
		case "starttls":
			c.TLS = "starttls"
		case "none", "false", "0":
			c.TLS = "none"
		}
	}
	if c.Port == "" {
		switch c.TLS {
		case "ssl":
			c.Port = "465"
		case "none":
			c.Port = "25"
		default:
			c.Port = "587"
		}
	}
	if c.TLS == "" {
		if c.Port == "465" {
			c.TLS = "ssl"
		} else {
			c.TLS = "starttls"
		}
	}
	switch c.TLS {
	case "ssl", "tls", "true", "1":
		c.TLS = "ssl"
	case "none", "false", "0":
		c.TLS = "none"
	default:
		c.TLS = "starttls"
	}
	if c.From == "" {
		c.From = c.User
	}
	if c.ReportTo == "" {
		c.ReportTo = defaultReportEmail
	}
	return c
}

func encodeBody(b string) string {
	enc := base64.StdEncoding.EncodeToString([]byte(b))
	var out strings.Builder
	for len(enc) > 76 {
		out.WriteString(enc[:76])
		out.WriteString("\r\n")
		enc = enc[76:]
	}
	out.WriteString(enc)
	return out.String()
}

func headerFrom(from string) (header, addr string) {
	from = strings.TrimSpace(from)
	if i := strings.LastIndex(from, "<"); i >= 0 && strings.HasSuffix(from, ">") {
		addr = strings.TrimSpace(from[i+1 : len(from)-1])
		name := strings.TrimSpace(strings.Trim(from[:i], `"`))
		if name != "" && name != "Taskron" {
			return mime.QEncoding.Encode("utf-8", name) + " <" + addr + ">", addr
		}
		return mime.QEncoding.Encode("utf-8", "Taskron") + " <" + addr + ">", addr
	}
	addr = from
	return mime.QEncoding.Encode("utf-8", "Taskron") + " <" + addr + ">", addr
}

func buildEmailMessage(from, to, subject, textBody, htmlBody string) []byte {
	fromHeader, _ := headerFrom(from)
	boundary := "=_taskron_" + strconv.FormatInt(time.Now().UnixNano(), 36)
	var b strings.Builder
	b.WriteString("From: " + fromHeader + "\r\n")
	b.WriteString("To: " + to + "\r\n")
	b.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n")
	b.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: multipart/alternative; boundary=\"" + boundary + "\"\r\n\r\n")
	b.WriteString("--" + boundary + "\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: base64\r\n\r\n")
	b.WriteString(encodeBody(textBody) + "\r\n")
	b.WriteString("--" + boundary + "\r\n")
	b.WriteString("Content-Type: text/html; charset=UTF-8\r\nContent-Transfer-Encoding: base64\r\n\r\n")
	b.WriteString(encodeBody(htmlBody) + "\r\n")
	b.WriteString("--" + boundary + "--\r\n")
	return []byte(b.String())
}

// sendEmail delivers one message synchronously over SMTP.
func (s *Server) sendEmail(ctx context.Context, to []string, subject, textBody, htmlBody string) error {
	cfg := s.emailCfg(ctx)
	if !cfg.configured() {
		return errors.New("سرویس ایمیل هنوز تنظیم نشده است؛ میزبان SMTP، فرستنده و نام کاربری/رمز را در تنظیمات ایمیل وارد کنید.")
	}
	var addrs []string
	for _, t := range to {
		for _, x := range strings.Split(t, ",") {
			if x = strings.TrimSpace(x); x != "" {
				addrs = append(addrs, x)
			}
		}
	}
	if len(addrs) == 0 {
		return errors.New("گیرنده ایمیل مشخص نیست.")
	}
	toHeader := strings.Join(addrs, ", ")
	msg := buildEmailMessage(cfg.From, toHeader, subject, textBody, htmlBody)
	_, fromAddr := headerFrom(cfg.From)
	addr := net.JoinHostPort(cfg.Host, cfg.Port)
	dialer := &net.Dialer{Timeout: 20 * time.Second}

	var conn net.Conn
	var err error
	if cfg.TLS == "ssl" {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{ServerName: cfg.Host, MinVersion: tls.VersionTLS12})
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("اتصال به سرور ایمیل %s ناموفق بود: %v", addr, err)
	}
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	} else {
		_ = conn.SetDeadline(time.Now().Add(45 * time.Second))
	}
	c, err := smtp.NewClient(conn, cfg.Host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("شروع گفتگو با سرور ایمیل ناموفق بود: %v", err)
	}
	defer c.Close()
	if err := c.Hello("taskron.local"); err != nil {
		return fmt.Errorf("HELO ناموفق بود: %v", err)
	}
	if cfg.TLS == "starttls" {
		if ok, _ := c.Extension("STARTTLS"); ok {
			if err := c.StartTLS(&tls.Config{ServerName: cfg.Host, MinVersion: tls.VersionTLS12}); err != nil {
				return fmt.Errorf("STARTTLS ناموفق بود: %v", err)
			}
		} else if !strings.EqualFold(cfg.Host, "localhost") {
			return errors.New("سرور ایمیل از STARTTLS پشتیبانی نمی‌کند؛ رمزنگاری SSL یا none را انتخاب کنید.")
		}
	}
	if cfg.User != "" {
		auth := smtp.PlainAuth("", cfg.User, cfg.Pass, cfg.Host)
		if ok, _ := c.Extension("AUTH"); ok {
			if err := c.Auth(auth); err != nil {
				return fmt.Errorf("احراز هویت SMTP ناموفق بود: %v", err)
			}
		} else if cfg.TLS == "none" {
			return errors.New("سرور ایمیل AUTH ندارد و اتصال بدون رمزنگاری است.")
		}
	}
	if err := c.Mail(fromAddr); err != nil {
		return fmt.Errorf("تعیین فرستنده ناموفق بود: %v", err)
	}
	for _, rcpt := range addrs {
		if err := c.Rcpt(rcpt); err != nil {
			return fmt.Errorf("تعیین گیرنده %s ناموفق بود: %v", rcpt, err)
		}
	}
	wc, err := c.Data()
	if err != nil {
		return fmt.Errorf("شروع ارسال ایمیل ناموفق بود: %v", err)
	}
	if _, err := wc.Write(msg); err != nil {
		_ = wc.Close()
		return fmt.Errorf("نوشتن ایمیل ناموفق بود: %v", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("پایان ارسال ایمیل ناموفق بود: %v", err)
	}
	_ = c.Quit()
	return nil
}

// sendEmailAsync sends in the background so user requests and notifications
// never wait on the SMTP server.
func (s *Server) sendEmailAsync(to []string, subject, textBody, htmlBody string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		if !s.emailCfg(ctx).configured() {
			logger.Debug("email skipped: SMTP is not configured", "subject", subject)
			return
		}
		if err := s.sendEmail(ctx, to, subject, textBody, htmlBody); err != nil {
			logger.Warn("email delivery failed", "subject", subject, "err", err)
			return
		}
		logger.Info("email delivered", "subject", subject, "to", strings.Join(to, ","))
	}()
}

func (s *Server) emailCard(title, subtitle, bodyHTML string, rows [][2]string) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html dir="rtl" lang="fa"><head><meta charset="utf-8"><link href="https://fonts.googleapis.com/css2?family=Vazirmatn:wght@400;700&display=swap" rel="stylesheet"></head>`)
	b.WriteString(`<body style="margin:0;padding:24px;background:#f4f6f9;font-family:Vazirmatn,Tahoma,sans-serif;color:#1f2937;direction:rtl;text-align:right">`)
	b.WriteString(`<div dir="rtl" style="max-width:640px;margin:0 auto;background:#ffffff;border:1px solid #e3e8ef;border-radius:12px;overflow:hidden;direction:rtl;text-align:right">`)
	b.WriteString(`<div style="background:#0f2a4a;color:#ffffff;padding:18px 22px">`)
	b.WriteString(`<div style="font-size:18px;font-weight:700">` + html.EscapeString(title) + `</div>`)
	if subtitle != "" {
		b.WriteString(`<div style="font-size:12px;color:#c7d6ea;margin-top:4px">` + html.EscapeString(subtitle) + `</div>`)
	}
	b.WriteString(`</div><div style="padding:20px 22px">`)
	if len(rows) > 0 {
		b.WriteString(`<table dir="rtl" style="width:100%;border-collapse:collapse;font-size:13px;margin-bottom:16px;direction:rtl;text-align:right">`)
		for _, r := range rows {
			b.WriteString(`<tr><td style="width:130px;padding:7px 10px;background:#f6f8fb;border:1px solid #e3e8ef;font-weight:700;color:#0f2a4a;vertical-align:top;text-align:right">` + html.EscapeString(r[0]) + `</td>`)
			b.WriteString(`<td style="padding:7px 10px;border:1px solid #e3e8ef;vertical-align:top;text-align:right">` + html.EscapeString(r[1]) + `</td></tr>`)
		}
		b.WriteString(`</table>`)
	}
	if bodyHTML != "" {
		b.WriteString(`<div style="font-size:13.5px;line-height:2;white-space:pre-wrap;background:#f8fafd;border:1px solid #e1e8f3;border-radius:8px;padding:14px;margin-bottom:16px">` + html.EscapeString(bodyHTML) + `</div>`)
	}
	b.WriteString(`<div style="font-size:11.5px;color:#6b7280;border-top:1px solid #e3e8ef;padding-top:12px">Taskron — این ایمیل به‌صورت خودکار ارسال شده است.</div>`)
	b.WriteString(`</div></div></body></html>`)
	return b.String()
}

// mailDetails sends a separate email with full details for one mailbox message.
func (s *Server) emailMailDetails(id int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	to := s.emailCfg(ctx).ReportTo
	var subject, body, fromName, fromRole, toName, toRole, org string
	var createdAt time.Time
	var parentID, ticketID *int64
	err := dbQueryRow(ctx, s.DB, `SELECT m.subject, m.body, m.created_at, m.parent_id, m.ticket_id,
		COALESCE(f.full_name, '—'), COALESCE(f.role, ''), COALESCE(t.full_name, '—'), COALESCE(t.role, ''), COALESCE(o.name, '—')
		FROM mails m LEFT JOIN users f ON f.id=m.from_id LEFT JOIN users t ON t.id=m.to_id LEFT JOIN organizations o ON o.id=m.org_id WHERE m.id=?/*$1*/`, id).
		Scan(&subject, &body, &createdAt, &parentID, &ticketID, &fromName, &fromRole, &toName, &toRole, &org)
	if err != nil {
		logger.Warn("mail details email skipped", "mail_id", id, "err", err)
		return
	}
	if fromRole != "" {
		fromRole = RoleLabels[fromRole]
	}
	if toRole != "" {
		toRole = RoleLabels[toRole]
	}
	rows := [][2]string{
		{"فرستنده", fmt.Sprintf("%s (%s)", fromName, fromRole)},
		{"گیرنده", fmt.Sprintf("%s (%s)", toName, toRole)},
		{"سازمان", org},
		{"موضوع", subject},
		{"زمان", JDateTime(createdAt)},
		{"شناسه پیام", strconv.FormatInt(id, 10)},
	}
	if parentID != nil {
		rows = append(rows, [2]string{"در پاسخ به", strconv.FormatInt(*parentID, 10)})
	}
	if ticketID != nil {
		rows = append(rows, [2]string{"تیکت مرتبط", strconv.FormatInt(*ticketID, 10)})
	}
	textBody := fmt.Sprintf("پیام جدید در Taskron\nفرستنده: %s (%s)\nگیرنده: %s (%s)\nسازمان: %s\nموضوع: %s\nزمان: %s\n\n%s\n",
		fromName, fromRole, toName, toRole, org, subject, JDateTime(createdAt), body)
	htmlBody := s.emailCard("پیام جدید در Taskron", subject, body, rows)
	s.sendEmailAsync([]string{to}, "[Taskron] پیام: "+subject, textBody, htmlBody)
}

// emailLetterDetails sends a separate email with full details for one letter.
func (s *Server) emailLetterDetails(id int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	to := s.emailCfg(ctx).ReportTo
	var number, title, body, kind, status, note, fromName, fromRole, reviewerName, org string
	var createdAt time.Time
	err := dbQueryRow(ctx, s.DB, `SELECT l.number, l.title, l.body, l.kind, l.status, l.review_note, l.created_at,
		COALESCE(f.full_name, '—'), COALESCE(f.role, ''), COALESCE(rv.full_name, '—'), COALESCE(o.name, '—')
		FROM letters l LEFT JOIN users f ON f.id=l.from_id LEFT JOIN users rv ON rv.id=l.reviewer_id LEFT JOIN organizations o ON o.id=l.org_id WHERE l.id=?/*$1*/`, id).
		Scan(&number, &title, &body, &kind, &status, &note, &createdAt, &fromName, &fromRole, &reviewerName, &org)
	if err != nil {
		logger.Warn("letter details email skipped", "letter_id", id, "err", err)
		return
	}
	if fromRole != "" {
		fromRole = RoleLabels[fromRole]
	}
	rows := [][2]string{
		{"شماره نامه", number},
		{"فرستنده", fmt.Sprintf("%s (%s)", fromName, fromRole)},
		{"سازمان", org},
		{"نوع نامه", LetterKinds[kind]},
		{"وضعیت", LetterStatusLabels[status]},
		{"بررسی‌کننده", reviewerName},
		{"زمان ثبت", JDateTime(createdAt)},
		{"موضوع", title},
	}
	textBody := fmt.Sprintf("نامه جدید در Taskron\nشماره: %s\nفرستنده: %s (%s)\nسازمان: %s\nنوع: %s\nوضعیت: %s\nبررسی‌کننده: %s\nزمان: %s\nموضوع: %s\n\n%s\n",
		number, fromName, fromRole, org, LetterKinds[kind], LetterStatusLabels[status], reviewerName, JDateTime(createdAt), title, body)
	htmlBody := s.emailCard("نامه Taskron ✉️", number+" — "+title, body, rows)
	s.sendEmailAsync([]string{to}, fmt.Sprintf("نامه Taskron ✉️ — %s: %s", number, title), textBody, htmlBody)
}

func mapNum(v any) int64 {
	switch t := v.(type) {
	case int64:
		return t
	case int:
		return int64(t)
	case float64:
		return int64(t)
	case []byte:
		n, _ := strconv.ParseInt(strings.TrimSpace(string(t)), 10, 64)
		return n
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(t), 10, 64)
		return n
	}
	return 0
}

// buildUserReport creates a platform-wide user report (HTML + plain text).
func (s *Server) buildUserReport(ctx context.Context) (subject, textBody, htmlBody string, err error) {
	now := time.Now()
	var total, active, newUsers, activeLogin int64
	err = dbQueryRow(ctx, s.DB, `SELECT count(*),
		COALESCE(sum(active), 0),
		COALESCE(sum(created_at >= DATE_SUB(NOW(), INTERVAL 3 HOUR)), 0),
		COALESCE(sum(last_login >= DATE_SUB(NOW(), INTERVAL 3 HOUR)), 0) FROM users`).Scan(&total, &active, &newUsers, &activeLogin)
	if err != nil {
		return
	}
	roles, _ := s.list(ctx, `SELECT role, count(*) AS n, COALESCE(sum(active), 0) AS active FROM users GROUP BY role ORDER BY n DESC`)
	orgs, _ := s.list(ctx, `SELECT COALESCE(o.name, 'بدون سازمان') AS org, count(*) AS n, COALESCE(sum(u.active), 0) AS active
		FROM users u LEFT JOIN organizations o ON o.id=u.org_id GROUP BY o.id, o.name ORDER BY n DESC`)
	recent, _ := s.list(ctx, `SELECT full_name, username, role, email, last_login, created_at FROM users ORDER BY created_at DESC LIMIT 15`)
	var taskTotal, taskOpen, ticketOpen, mailTotal, letterTotal int64
	dbQueryRow(ctx, s.DB, `SELECT (SELECT count(*) FROM tasks), (SELECT count(*) FROM tasks WHERE status NOT IN ('done','rejected')),
		(SELECT count(*) FROM tickets WHERE status NOT IN ('closed')), (SELECT count(*) FROM mails), (SELECT count(*) FROM letters)`).
		Scan(&taskTotal, &taskOpen, &ticketOpen, &mailTotal, &letterTotal)
	taskStatuses, _ := s.list(ctx, `SELECT status, count(*) AS n FROM tasks GROUP BY status ORDER BY n DESC`)
	statusChanges, _ := s.list(ctx, `SELECT t.task_key, t.title, COALESCE(u.full_name, u.username, 'سیستم') AS user_name,
		h.old_value, h.new_value, h.created_at
		FROM task_history h
		JOIN tasks t ON t.id = h.task_id
		LEFT JOIN users u ON u.id = h.user_id
		WHERE h.field = 'status' AND h.created_at >= DATE_SUB(NOW(), INTERVAL 3 HOUR)
		ORDER BY h.created_at DESC LIMIT 30`)

	subject = fmt.Sprintf("گزارش Taskron 〽 — %s", JDateTime(now))
	var t strings.Builder
	fmt.Fprintf(&t, "گزارش کلی کاربران پلتفرم Taskron\nزمان گزارش: %s\n\n", JDateTime(now))
	fmt.Fprintf(&t, "کل کاربران: %d\nکاربران فعال: %d\nغیرفعال: %d\nورود جدید در ۳ ساعت اخیر: %d\nثبت‌نام در ۳ ساعت اخیر: %d\n\n", total, active, total-active, activeLogin, newUsers)
	t.WriteString("تفکیک بر اساس نقش:\n")
	for _, r := range roles {
		role := fmt.Sprint(r["role"])
		label := RoleLabels[role]
		if label == "" {
			label = role
		}
		fmt.Fprintf(&t, "- %s: %d (فعال: %d)\n", label, mapNum(r["n"]), mapNum(r["active"]))
	}
	t.WriteString("\nتفکیک بر اساس سازمان:\n")
	for _, o := range orgs {
		fmt.Fprintf(&t, "- %s: %d (فعال: %d)\n", fmt.Sprint(o["org"]), mapNum(o["n"]), mapNum(o["active"]))
	}
	t.WriteString("\nفعالیت پلتفرم:\n")
	fmt.Fprintf(&t, "- تسک‌ها: %d (باز: %d)\n- تیکت‌های باز: %d\n- پیام‌ها: %d\n- نامه‌ها: %d\n", taskTotal, taskOpen, ticketOpen, mailTotal, letterTotal)
	t.WriteString("\nوضعیت فعلی تسک‌ها:\n")
	for _, ts := range taskStatuses {
		st := fmt.Sprint(ts["status"])
		label := TaskStatusLabels[st]
		if label == "" {
			label = st
		}
		fmt.Fprintf(&t, "- %s: %d\n", label, mapNum(ts["n"]))
	}
	t.WriteString("\nتغییر وضعیت‌های ۳ ساعت اخیر:\n")
	if len(statusChanges) == 0 {
		t.WriteString("- تغییری ثبت نشده است.\n")
	} else {
		for _, ch := range statusChanges {
			oldL := TaskStatusLabels[fmt.Sprint(ch["old_value"])]
			if oldL == "" {
				oldL = fmt.Sprint(ch["old_value"])
			}
			newL := TaskStatusLabels[fmt.Sprint(ch["new_value"])]
			if newL == "" {
				newL = fmt.Sprint(ch["new_value"])
			}
			fmt.Fprintf(&t, "- %s (%s): %s ← %s توسط %s (%s)\n", fmt.Sprint(ch["task_key"]), fmt.Sprint(ch["title"]), oldL, newL, fmt.Sprint(ch["user_name"]), fmt.Sprint(ch["created_at"]))
		}
	}

	var h strings.Builder
	h.WriteString(`<!doctype html><html dir="rtl" lang="fa"><head><meta charset="utf-8"><link href="https://fonts.googleapis.com/css2?family=Vazirmatn:wght@400;700&display=swap" rel="stylesheet"></head><body style="margin:0;padding:24px;background:#f4f6f9;font-family:Vazirmatn,Tahoma,sans-serif;color:#1f2937;direction:rtl;text-align:right">`)
	h.WriteString(`<div dir="rtl" style="max-width:720px;margin:0 auto;background:#ffffff;border:1px solid #e3e8ef;border-radius:12px;overflow:hidden;direction:rtl;text-align:right">`)
	h.WriteString(`<div style="background:#0f2a4a;color:#ffffff;padding:18px 22px"><div style="font-size:18px;font-weight:700">گزارش Taskron 〽</div>`)
	h.WriteString(`<div style="font-size:12px;color:#c7d6ea;margin-top:4px">` + html.EscapeString(JDateTime(now)) + ` — گزارش خودکار هر سه ساعت</div></div><div style="padding:20px 22px">`)
	h.WriteString(`<table dir="rtl" style="width:100%;border-collapse:collapse;font-size:13px;margin-bottom:16px;direction:rtl"><tr>`)
	kpis := [][2]string{{"کل کاربران", strconv.FormatInt(total, 10)}, {"فعال", strconv.FormatInt(active, 10)}, {"غیرفعال", strconv.FormatInt(total-active, 10)},
		{"ورود ۳ ساعت اخیر", strconv.FormatInt(activeLogin, 10)}, {"ثبت‌نام ۳ ساعت اخیر", strconv.FormatInt(newUsers, 10)}}
	for _, k := range kpis {
		h.WriteString(`<td style="padding:10px;border:1px solid #e3e8ef;background:#f6f8fb;text-align:center"><div style="font-size:11.5px;color:#6b7280">` + k[0] + `</div><div style="font-size:20px;font-weight:700;color:#0f2a4a;margin-top:4px">` + k[1] + `</div></td>`)
	}
	h.WriteString(`</tr></table>`)
	table := func(title string, headers [2]string, rows [][2]string) {
		h.WriteString(`<div style="font-size:14px;font-weight:700;color:#0f2a4a;margin:14px 0 8px;text-align:right">` + html.EscapeString(title) + `</div>`)
		h.WriteString(`<table dir="rtl" style="width:100%;border-collapse:collapse;font-size:13px;margin-bottom:12px;direction:rtl;text-align:right"><tr><th style="padding:7px 10px;border:1px solid #e3e8ef;background:#eef3f9;text-align:right">` + headers[0] + `</th><th style="padding:7px 10px;border:1px solid #e3e8ef;background:#eef3f9;text-align:right">` + headers[1] + `</th></tr>`)
		for _, r := range rows {
			h.WriteString(`<tr><td style="padding:7px 10px;border:1px solid #e3e8ef;text-align:right">` + html.EscapeString(r[0]) + `</td><td style="padding:7px 10px;border:1px solid #e3e8ef;text-align:right">` + html.EscapeString(r[1]) + `</td></tr>`)
		}
		h.WriteString(`</table>`)
	}
	roleRows := make([][2]string, 0, len(roles))
	for _, r := range roles {
		role := fmt.Sprint(r["role"])
		label := RoleLabels[role]
		if label == "" {
			label = role
		}
		roleRows = append(roleRows, [2]string{label, fmt.Sprintf("%d (فعال: %d)", mapNum(r["n"]), mapNum(r["active"]))})
	}
	table("تفکیک بر اساس نقش", [2]string{"نقش", "تعداد"}, roleRows)
	orgRows := make([][2]string, 0, len(orgs))
	for _, o := range orgs {
		orgRows = append(orgRows, [2]string{fmt.Sprint(o["org"]), fmt.Sprintf("%d (فعال: %d)", mapNum(o["n"]), mapNum(o["active"]))})
	}
	table("تفکیک بر اساس سازمان", [2]string{"سازمان", "تعداد"}, orgRows)
	table("فعالیت پلتفرم", [2]string{"بخش", "تعداد"}, [][2]string{
		{"تسک‌ها (کل / باز)", fmt.Sprintf("%d / %d", taskTotal, taskOpen)},
		{"تیکت‌های باز", strconv.FormatInt(ticketOpen, 10)},
		{"پیام‌ها", strconv.FormatInt(mailTotal, 10)},
		{"نامه‌ها", strconv.FormatInt(letterTotal, 10)},
	})
	statusRows := make([][2]string, 0, len(taskStatuses))
	for _, ts := range taskStatuses {
		st := fmt.Sprint(ts["status"])
		label := TaskStatusLabels[st]
		if label == "" {
			label = st
		}
		statusRows = append(statusRows, [2]string{label, strconv.FormatInt(mapNum(ts["n"]), 10)})
	}
	table("وضعیت فعلی تسک‌ها", [2]string{"وضعیت", "تعداد"}, statusRows)
	changeRows := make([][2]string, 0, len(statusChanges))
	for _, ch := range statusChanges {
		oldL := TaskStatusLabels[fmt.Sprint(ch["old_value"])]
		if oldL == "" {
			oldL = fmt.Sprint(ch["old_value"])
		}
		newL := TaskStatusLabels[fmt.Sprint(ch["new_value"])]
		if newL == "" {
			newL = fmt.Sprint(ch["new_value"])
		}
		key := fmt.Sprintf("%s — %s", fmt.Sprint(ch["task_key"]), fmt.Sprint(ch["title"]))
		val := fmt.Sprintf("%s از «%s» به «%s» (%s)", fmt.Sprint(ch["user_name"]), oldL, newL, fmt.Sprint(ch["created_at"]))
		changeRows = append(changeRows, [2]string{key, val})
	}
	if len(changeRows) == 0 {
		changeRows = append(changeRows, [2]string{"—", "در ۳ ساعت اخیر تغییر وضعیتی ثبت نشده است."})
	}
	table("تغییر وضعیت‌های ۳ ساعت اخیر", [2]string{"تسک", "جزئیات تغییر"}, changeRows)

	todayChanges, _ := s.list(ctx, `SELECT u.id AS user_id, COALESCE(u.full_name, u.username) AS user_name,
		t.task_key, t.title, h.old_value, h.new_value, h.created_at
		FROM users u
		LEFT JOIN task_history h ON h.user_id = u.id AND h.field = 'status' AND DATE(h.created_at) = CURDATE()
		LEFT JOIN tasks t ON t.id = h.task_id
		WHERE u.active = 1
		ORDER BY u.full_name ASC, h.created_at DESC`)
	userChangeMap := map[string][]string{}
	userOrder := []string{}
	seenUser := map[string]bool{}
	for _, row := range todayChanges {
		name := fmt.Sprint(row["user_name"])
		if !seenUser[name] {
			seenUser[name] = true
			userOrder = append(userOrder, name)
		}
		if row["task_key"] == nil || fmt.Sprint(row["task_key"]) == "" {
			continue
		}
		oldL := TaskStatusLabels[fmt.Sprint(row["old_value"])]
		if oldL == "" {
			oldL = fmt.Sprint(row["old_value"])
		}
		newL := TaskStatusLabels[fmt.Sprint(row["new_value"])]
		if newL == "" {
			newL = fmt.Sprint(row["new_value"])
		}
		entry := fmt.Sprintf("%s (%s): %s به %s", fmt.Sprint(row["task_key"]), fmt.Sprint(row["title"]), oldL, newL)
		userChangeMap[name] = append(userChangeMap[name], entry)
	}
	if len(userOrder) > 0 {
		perUserRows := make([][2]string, 0, len(userOrder))
		for _, name := range userOrder {
			if entries := userChangeMap[name]; len(entries) > 0 {
				perUserRows = append(perUserRows, [2]string{name, strings.Join(entries, " | ")})
			} else {
				perUserRows = append(perUserRows, [2]string{name, "امروز تغییری ثبت نکرده است"})
			}
		}
		table("عملکرد امروز کاربران (به تفکیک فرد)", [2]string{"کاربر", "تغییر وضعیت‌های امروز"}, perUserRows)
	}
	recentRows := make([][2]string, 0, len(recent))
	for _, u := range recent {
		role := fmt.Sprint(u["role"])
		label := RoleLabels[role]
		if label == "" {
			label = role
		}
		line := fmt.Sprintf("%s (%s) — %s", fmt.Sprint(u["full_name"]), label, fmt.Sprint(u["email"]))
		if u["last_login"] != nil {
			line += " — آخرین ورود: " + fmt.Sprint(u["last_login"])
		} else {
			line += " — بدون ورود"
		}
		recentRows = append(recentRows, [2]string{fmt.Sprint(u["username"]), line})
	}
	table("تازه‌ترین کاربران", [2]string{"نام کاربری", "مشخصات"}, recentRows)
	h.WriteString(`<div style="font-size:11.5px;color:#6b7280;border-top:1px solid #e3e8ef;padding-top:12px">Taskron — گزارش خودکار کاربران هر سه ساعت به مدیر ارشد ارسال می‌شود.</div>`)
	h.WriteString(`</div></div></body></html>`)
	return subject, t.String(), h.String(), nil
}

// sendUserReport builds and sends the platform user report right now.
func (s *Server) sendUserReport(ctx context.Context) error {
	cfg := s.emailCfg(ctx)
	if !cfg.configured() {
		return errors.New("سرویس ایمیل هنوز تنظیم نشده است؛ ابتدا تنظیمات SMTP را کامل کنید.")
	}
	subject, textBody, htmlBody, err := s.buildUserReport(ctx)
	if err != nil {
		return err
	}
	if err := s.sendEmail(ctx, []string{cfg.ReportTo}, subject, textBody, htmlBody); err != nil {
		return err
	}
	_ = s.settingSet(ctx, settingReportLast, time.Now().UTC().Format(time.RFC3339))
	return nil
}

// StartReportScheduler sends the user report every three hours while the API is alive.
func (s *Server) StartReportScheduler(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if !s.emailCfg(ctx).configured() {
				continue
			}
			var last string
			dbQueryRow(ctx, s.DB, "SELECT `value` FROM app_settings WHERE `key`=?/*$1*/", settingReportLast).Scan(&last)
			prev, err := time.Parse(time.RFC3339, strings.TrimSpace(last))
			if err == nil && time.Since(prev) < reportInterval {
				continue
			}
			rctx, cancel := context.WithTimeout(ctx, 90*time.Second)
			if err := s.sendUserReport(rctx); err != nil {
				logger.Warn("scheduled user report failed", "err", err)
			} else {
				logger.Info("scheduled user report sent")
			}
			cancel()
		}
	}
}

func maskSecret(v string) string {
	if v == "" {
		return ""
	}
	r := []rune(v)
	if len(r) <= 4 {
		return "••••"
	}
	return "••••" + string(r[len(r)-4:])
}

func (s *Server) emailAdminGet(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	c := s.emailCfg(ctx)
	var last string
	dbQueryRow(ctx, s.DB, "SELECT `value` FROM app_settings WHERE `key`=?/*$1*/", settingReportLast).Scan(&last)
	writeJSON(w, 200, H{
		"host": c.Host, "port": c.Port, "user": c.User, "pass_hint": maskSecret(c.Pass), "has_pass": c.Pass != "",
		"from": c.From, "tls": c.TLS, "report_email": c.ReportTo, "configured": c.configured(), "last_report_at": last,
		"from_env": s.settingGet(ctx, settingSMTPHost, "") == "" && strings.TrimSpace(os.Getenv("SMTP_HOST")) != "",
	})
	return nil
}

func (s *Server) emailAdminSave(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Host        string `json:"host"`
		Port        string `json:"port"`
		User        string `json:"user"`
		Pass        string `json:"pass"`
		From        string `json:"from"`
		TLS         string `json:"tls"`
		ReportEmail string `json:"report_email"`
		ClearPass   bool   `json:"clear_pass"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	in.Host = strings.TrimSpace(in.Host)
	in.Port = strings.TrimSpace(in.Port)
	in.User = strings.TrimSpace(in.User)
	in.From = strings.TrimSpace(in.From)
	in.TLS = strings.ToLower(strings.TrimSpace(in.TLS))
	in.ReportEmail = strings.TrimSpace(in.ReportEmail)
	if in.Port == "" {
		switch in.TLS {
		case "ssl":
			in.Port = "465"
		case "none":
			in.Port = "25"
		default:
			in.Port = "587"
		}
	}
	if p, err := strconv.Atoi(in.Port); err != nil || p < 1 || p > 65535 {
		return FieldErr(map[string]string{"port": "شماره پورت معتبر نیست."})
	}
	if in.TLS != "ssl" && in.TLS != "starttls" && in.TLS != "none" {
		in.TLS = "starttls"
	}
	if in.ReportEmail != "" && (!strings.Contains(in.ReportEmail, "@") || strings.ContainsAny(in.ReportEmail, " \t\r\n")) {
		return FieldErr(map[string]string{"report_email": "ایمیل گزارش معتبر نیست."})
	}
	if in.ReportEmail == "" {
		in.ReportEmail = defaultReportEmail
	}
	values := map[string]string{
		settingSMTPHost: in.Host, settingSMTPPort: in.Port, settingSMTPUser: in.User, settingSMTPFrom: in.From,
		settingSMTPTLS: in.TLS, settingReportEmail: in.ReportEmail,
	}
	for k, v := range values {
		if err := s.settingSet(ctx, k, v); err != nil {
			return err
		}
	}
	if in.ClearPass {
		if err := s.settingSet(ctx, settingSMTPPass, ""); err != nil {
			return err
		}
	} else if in.Pass != "" {
		if err := s.settingSet(ctx, settingSMTPPass, in.Pass); err != nil {
			return err
		}
	}
	writeJSON(w, 200, H{"ok": true})
	return nil
}

func (s *Server) emailAdminTest(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		To string `json:"to"`
	}
	_ = decode(r, &in)
	to := strings.TrimSpace(in.To)
	if to == "" {
		to = s.emailCfg(r.Context()).ReportTo
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	now := JDateTime(time.Now())
	textBody := "این یک ایمیل آزمایشی از Taskron است.\nزمان: " + now + "\n"
	htmlBody := s.emailCard("ایمیل آزمایشی Taskron", now, "اگر این ایمیل را می‌بینید، تنظیمات SMTP درست کار می‌کند.", [][2]string{{"زمان", now}, {"گیرنده", to}})
	if err := s.sendEmail(ctx, []string{to}, "ایمیل آزمایشی Taskron", textBody, htmlBody); err != nil {
		return Err(http.StatusBadRequest, err.Error())
	}
	writeJSON(w, 200, H{"ok": true, "to": to})
	return nil
}

func (s *Server) emailAdminReport(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	if err := s.sendUserReport(ctx); err != nil {
		return Err(http.StatusBadRequest, err.Error())
	}
	writeJSON(w, 200, H{"ok": true, "to": s.emailCfg(ctx).ReportTo})
	return nil
}
