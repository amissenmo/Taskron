package app

// Scheduled health checks for the super admin API panel.
// The administrator chooses an interval; critical parts of the platform are probed
// automatically and each result stores the status code, the problem and a suggested fix.

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	settingHealthEnabled  = "api_health_enabled"
	settingHealthInterval = "api_health_interval_minutes"
	settingHealthLast     = "api_health_last_run"
)

type healthResult struct {
	Endpoint   string `json:"endpoint"`
	StatusCode int    `json:"status_code"`
	OK         bool   `json:"ok"`
	Problem    string `json:"problem"`
	Solution   string `json:"solution"`
	Detail     string `json:"detail"`
	LatencyMS  int    `json:"latency_ms"`
	CheckedAt  string `json:"checked_at"`
}

func (s *Server) healthInterval(ctx context.Context) int {
	n, err := strconv.Atoi(s.settingGet(ctx, settingHealthInterval, "60"))
	if err != nil || n < 1 {
		return 60
	}
	if n > 1440 {
		return 1440
	}
	return n
}

func (s *Server) healthEnabled(ctx context.Context) bool {
	return s.settingGet(ctx, settingHealthEnabled, "0") == "1"
}

func (s *Server) healthChecks(ctx context.Context, limit int) []healthResult {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	rows, err := dbQuery(ctx, s.DB, `SELECT endpoint, status_code, ok, problem, solution, detail, latency_ms, checked_at
		FROM api_health_checks ORDER BY checked_at DESC LIMIT ?/*$1*/`, limit)
	if err != nil {
		return []healthResult{}
	}
	defer rows.Close()
	out := []healthResult{}
	for rows.Next() {
		var h healthResult
		var at time.Time
		if err := rows.Scan(&h.Endpoint, &h.StatusCode, &h.OK, &h.Problem, &h.Solution, &h.Detail, &h.LatencyMS, &at); err != nil {
			continue
		}
		h.CheckedAt = JDate(at)
		out = append(out, h)
	}
	return out
}

func (s *Server) saveHealthResult(ctx context.Context, h healthResult) {
	_, err := dbExec(ctx, s.DB, `INSERT INTO api_health_checks(endpoint, status_code, ok, problem, solution, detail, latency_ms)
		VALUES (?/*$1*/,?/*$2*/,?/*$3*/,?/*$4*/,?/*$5*/,?/*$6*/,?/*$7*/)`, h.Endpoint, h.StatusCode, h.OK, h.Problem, h.Solution, h.Detail, h.LatencyMS)
	if err != nil {
		logger.Warn("health check save", "err", err)
	}
}

func (s *Server) probeHTTP(ctx context.Context) healthResult {
	addr := s.Cfg.Addr
	if addr == "" {
		addr = ":8080"
	}
	if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}
	url := "http://" + addr + "/api/health"
	h := healthResult{Endpoint: "/api/health"}
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		h.StatusCode, h.Problem, h.Solution = 0, "آدرس سرویس نامعتبر است.", "متغیر ADDR را بررسی کنید."
		return h
	}
	resp, err := s.http.Do(req)
	if err != nil {
		h.StatusCode, h.Problem, h.Solution = 0, "سرویس API پاسخ نمیدهد.", "فرآیند بکاند را بررسی و مجدداً اجرا کنید."
		h.Detail = err.Error()
		h.LatencyMS = int(time.Since(start).Milliseconds())
		return h
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	h.StatusCode = resp.StatusCode
	h.OK = resp.StatusCode >= 200 && resp.StatusCode < 300
	h.LatencyMS = int(time.Since(start).Milliseconds())
	h.Detail = truncate(string(raw), 240)
	if !h.OK {
		h.Problem = fmt.Sprintf("سرویس با کد %d پاسخ داد.", resp.StatusCode)
		h.Solution = "لاگ بکاند و مهاجرتهای دیتابیس را بررسی کنید."
	}
	return h
}

func (s *Server) probeDatabase(ctx context.Context) healthResult {
	h := healthResult{Endpoint: "MySQL"}
	start := time.Now()
	var users, tasks, logs int64
	err := dbQueryRow(ctx, s.DB, `SELECT (SELECT count(*) FROM users), (SELECT count(*) FROM tasks), (SELECT count(*) FROM audit_logs)`).Scan(&users, &tasks, &logs)
	h.LatencyMS = int(time.Since(start).Milliseconds())
	if err != nil {
		h.StatusCode, h.Problem, h.Solution = 500, "دیتابیس در دسترس نیست یا جداول حیاتی یافت نشدند.", "اتصال DATABASE_URL، سرویس MySQL و مهاجرتهای 001 تا 006 را بررسی کنید."
		h.Detail = err.Error()
		return h
	}
	h.StatusCode, h.OK = 200, true
	h.Detail = fmt.Sprintf("کاربران: %d · تسکها: %d · لاگها: %d", users, tasks, logs)
	return h
}

func (s *Server) probeSettings(ctx context.Context) healthResult {
	h := healthResult{Endpoint: "تنظیمات ایجنت"}
	llm := s.llm()
	if llm.Key == "" {
		h.StatusCode, h.OK = 200, true
		h.Detail = "بدون کلید API؛ ایجنت از پایگاه دانش پاسخ میدهد."
		return h
	}
	models, ms, err := s.llmModelsCall(ctx, llm.Key, llm.BaseURL)
	h.LatencyMS = ms
	if err != nil {
		h.StatusCode, h.Problem, h.Solution = 502, "کلید یا آدرس سرویس هوش مصنوعی کار نمیکند.", "کلید GapGPT و آدرس سرویس را در پنل API بررسی کنید."
		h.Detail = err.Error()
		return h
	}
	h.StatusCode, h.OK = 200, true
	h.Detail = fmt.Sprintf("مدل فعلی: %s · %d مدل در دسترس", llm.Model, len(models))
	return h
}

func (s *Server) runHealthChecks(ctx context.Context, r *http.Request, u *User) []healthResult {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	results := []healthResult{s.probeHTTP(ctx), s.probeDatabase(ctx), s.probeSettings(ctx)}
	for _, h := range results {
		s.saveHealthResult(ctx, h)
	}
	s.settingSet(ctx, settingHealthLast, time.Now().Format(time.RFC3339))
	if u != nil {
		s.audit(r, u, "system", "اجرای تست سلامت سرویسها", "system", "api_health", fmt.Sprintf("%d بررسی", len(results)))
	}
	return results
}

func (s *Server) apiHealthGet(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	var last string
	dbQueryRow(ctx, s.DB, `SELECT value FROM app_settings WHERE key=?/*$1*/`, settingHealthLast).Scan(&last)
	writeJSON(w, 200, H{
		"enabled":  s.healthEnabled(ctx),
		"interval": s.healthInterval(ctx),
		"last_run": last,
		"checks":   s.healthChecks(ctx, 60),
	})
	return nil
}

func (s *Server) apiHealthSave(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Enabled  bool `json:"enabled"`
		Interval int  `json:"interval_minutes"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	if in.Interval < 1 || in.Interval > 1440 {
		return FieldErr(map[string]string{"interval_minutes": "بازه باید بین ۱ تا ۱۴۴۰ دقیقه باشد."})
	}
	ctx := r.Context()
	if err := s.settingSet(ctx, settingHealthEnabled, map[bool]string{true: "1", false: "0"}[in.Enabled]); err != nil {
		return err
	}
	if err := s.settingSet(ctx, settingHealthInterval, strconv.Itoa(in.Interval)); err != nil {
		return err
	}
	s.audit(r, u, "system", "تنظیم زمانبندی تست سلامت", "system", "api_health", fmt.Sprintf("هر %d دقیقه", in.Interval))
	writeJSON(w, 200, H{"ok": true, "detail": "زمانبندی ذخیره شد."})
	return nil
}

func (s *Server) apiHealthRun(w http.ResponseWriter, r *http.Request, u *User) error {
	results := s.runHealthChecks(r.Context(), r, u)
	writeJSON(w, 200, H{"ok": true, "results": results, "checks": s.healthChecks(r.Context(), 60)})
	return nil
}

// StartHealthScheduler runs in the background while the API is alive.
func (s *Server) StartHealthScheduler(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if !s.healthEnabled(ctx) {
				continue
			}
			var last string
			dbQueryRow(ctx, s.DB, `SELECT value FROM app_settings WHERE key=?/*$1*/`, settingHealthLast).Scan(&last)
			prev, err := time.Parse(time.RFC3339, last)
			if err != nil || time.Since(prev) >= time.Duration(s.healthInterval(ctx))*time.Minute {
				s.runHealthChecks(ctx, nil, nil)
			}
		}
	}
}
