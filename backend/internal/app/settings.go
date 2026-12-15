package app

// Runtime platform settings (LLM key/model) and the admin connection tester.
//
// The key can be set from the super admin's API page and is stored in app_settings.
// Environment variables still work as defaults, so an existing deployment keeps working.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	settingLLMKey       = "llm_api_key"
	settingLLMBaseURL   = "llm_base_url"
	settingLLMModel     = "llm_model"
	settingRewardPoints = "reward_threshold"
	defaultLLMBaseURL   = "https://api.gapgpt.ir/v1"
	defaultLLMModel     = "gpt-4o-mini"
)

type llmSettings struct {
	Key     string
	BaseURL string
	Model   string
}

// llm returns a consistent snapshot of the current LLM settings.
func (s *Server) llm() llmSettings {
	s.llmMu.RLock()
	defer s.llmMu.RUnlock()
	return s.llmCfg
}

func (s *Server) setLLM(v llmSettings) {
	s.llmMu.Lock()
	s.llmCfg = v
	s.llmMu.Unlock()
}

func (s *Server) settingGet(ctx context.Context, key, def string) string {
	var v string
	if err := dbQueryRow(ctx, s.DB, "SELECT `value` FROM app_settings WHERE `key`=?/*$1*/", key).Scan(&v); err != nil {
		return def
	}
	return v
}

func (s *Server) settingSet(ctx context.Context, key, value string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var existing string
	err = tx.QueryRowContext(ctx, "SELECT `value` FROM app_settings WHERE `key`=? LIMIT 1", key).Scan(&existing)
	if err == sql.ErrNoRows {
		if _, err := tx.ExecContext(ctx, "INSERT INTO app_settings (`key`, `value`, updated_at) VALUES (?, ?, NOW())", key, value); err != nil {
			return err
		}
		return tx.Commit()
	}
	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, "UPDATE app_settings SET `value`=?, updated_at=NOW() WHERE `key`=?", value, key); err != nil {
		return err
	}
	return tx.Commit()
}

// LoadRuntimeSettings applies saved settings over the environment defaults.
func (s *Server) LoadRuntimeSettings(ctx context.Context) {
	v := s.llm()
	if saved := strings.TrimSpace(s.settingGet(ctx, settingLLMKey, "")); saved != "" {
		v.Key = saved
	} else {
		v.Key = strings.TrimSpace(s.Cfg.GapGPTKey)
	}

	baseFallback := strings.TrimRight(strings.TrimSpace(s.Cfg.GapGPTBaseURL), "/")
	if baseFallback == "" {
		baseFallback = strings.TrimRight(strings.TrimSpace(v.BaseURL), "/")
	}
	if baseFallback == "" {
		baseFallback = defaultLLMBaseURL
	}
	v.BaseURL = strings.TrimRight(strings.TrimSpace(s.settingGet(ctx, settingLLMBaseURL, baseFallback)), "/")
	if v.BaseURL == "" {
		v.BaseURL = baseFallback
	}

	modelFallback := strings.TrimSpace(s.Cfg.GapGPTModel)
	if modelFallback == "" {
		modelFallback = strings.TrimSpace(v.Model)
	}
	if modelFallback == "" {
		modelFallback = defaultLLMModel
	}
	v.Model = strings.TrimSpace(s.settingGet(ctx, settingLLMModel, modelFallback))
	if v.Model == "" {
		v.Model = modelFallback
	}

	s.setLLM(v)
}

func (s *Server) rewardThreshold(ctx context.Context) int {
	n, err := strconv.Atoi(s.settingGet(ctx, settingRewardPoints, "100"))
	if err != nil || n < 1 {
		return 100
	}
	return n
}

func maskKey(k string) string {
	if k == "" {
		return ""
	}
	r := []rune(k)
	if len(r) <= 4 {
		return "••••"
	}
	return "••••••••" + string(r[len(r)-4:])
}

// ---------- GapGPT calls used by the tester ----------

func (s *Server) llmModelsCall(ctx context.Context, key, base string) ([]string, int, error) {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" {
		base = defaultLLMBaseURL
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/models", nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	start := time.Now()
	resp, err := s.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	ms := int(time.Since(start).Milliseconds())
	if resp.StatusCode != 200 {
		return nil, ms, fmt.Errorf("کد پاسخ %d: %s", resp.StatusCode, truncate(string(raw), 220))
	}
	var out struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
		Models []struct {
			ID string `json:"id"`
		} `json:"models"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, ms, fmt.Errorf("پاسخ فهرست مدل‌ها قابل خواندن نیست")
	}
	models := []string{}
	for _, m := range out.Data {
		if m.ID != "" {
			models = append(models, m.ID)
		}
	}
	if len(models) == 0 {
		for _, m := range out.Models {
			if m.ID != "" {
				models = append(models, m.ID)
			}
		}
	}
	if len(models) == 0 {
		return nil, ms, fmt.Errorf("فهرست مدل‌ها خالی است")
	}
	return models, ms, nil
}

func (s *Server) llmChatCall(ctx context.Context, key, base, model string) (string, int, error) {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" {
		base = defaultLLMBaseURL
	}
	body, _ := json.Marshal(map[string]any{
		"model": model, "temperature": 0, "max_tokens": 16,
		"messages": []chatMsg{{"user", "فقط بنویس: اتصال برقرار است"}},
	})
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	start := time.Now()
	resp, err := s.http.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	ms := int(time.Since(start).Milliseconds())
	if resp.StatusCode != 200 {
		return "", ms, fmt.Errorf("کد پاسخ %d: %s", resp.StatusCode, truncate(string(raw), 300))
	}
	var out struct {
		Choices []struct {
			Message chatMsg `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Choices) == 0 {
		return "", ms, fmt.Errorf("پاسخ مدل قابل خواندن نیست")
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), ms, nil
}

// ---------- handlers ----------

func (s *Server) llmGet(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	v := s.llm()
	writeJSON(w, 200, H{
		"has_key":  v.Key != "",
		"key_hint": maskKey(v.Key),
		"base_url": v.BaseURL,
		"model":    v.Model,
		"env_key":  s.Cfg.GapGPTKey != "",
		"source":   map[bool]string{true: "ذخیره‌شده در سامانه", false: "فایل تنظیمات (.env)"}[s.settingGet(ctx, settingLLMKey, "") != ""],
	})
	return nil
}

func (s *Server) llmSave(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		APIKey  string `json:"api_key"`
		BaseURL string `json:"base_url"`
		Model   string `json:"model"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	errs := map[string]string{}
	base := strings.TrimRight(strings.TrimSpace(in.BaseURL), "/")
	if base == "" {
		base = defaultLLMBaseURL
	}
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		errs["base_url"] = "آدرس باید با http:// یا https:// شروع شود."
	}
	model := strings.TrimSpace(in.Model)
	if model == "" {
		model = defaultLLMModel
	}
	if len(errs) > 0 {
		return FieldErr(errs)
	}
	key := strings.TrimSpace(in.APIKey)
	if key != "" {
		if err := s.settingSet(ctx, settingLLMKey, key); err != nil {
			return err
		}
	}
	if err := s.settingSet(ctx, settingLLMBaseURL, base); err != nil {
		return err
	}
	if err := s.settingSet(ctx, settingLLMModel, model); err != nil {
		return err
	}
	s.LoadRuntimeSettings(ctx)
	s.audit(r, u, "system", "ذخیره تنظیمات هوش مصنوعی", "settings", "llm", model+" · "+base)
	writeJSON(w, 200, H{"ok": true, "detail": "تنظیمات ذخیره شد.", "key_hint": maskKey(s.llm().Key), "has_key": s.llm().Key != ""})
	return nil
}

func (s *Server) llmClearKey(w http.ResponseWriter, r *http.Request, u *User) error {
	ctx := r.Context()
	if err := s.settingSet(ctx, settingLLMKey, ""); err != nil {
		return err
	}
	s.setLLM(llmSettings{BaseURL: s.Cfg.GapGPTBaseURL, Model: s.Cfg.GapGPTModel})
	s.LoadRuntimeSettings(ctx)
	s.audit(r, u, "system", "برداشتن کلید هوش مصنوعی", "settings", "llm", "")
	writeJSON(w, 200, H{"ok": true, "detail": "کلید API برداشته شد؛ ایجنت از پایگاه دانش پاسخ میدهد.", "has_key": false})
	return nil
}

func (s *Server) llmSetModel(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Model string `json:"model"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	model := strings.TrimSpace(in.Model)
	if model == "" {
		return FieldErr(map[string]string{"model": "مدل را انتخاب کنید."})
	}
	ctx := r.Context()
	if err := s.settingSet(ctx, settingLLMModel, model); err != nil {
		return err
	}
	s.LoadRuntimeSettings(ctx)
	s.audit(r, u, "system", "تغییر مدل هوش مصنوعی", "settings", "llm", model)
	writeJSON(w, 200, H{"ok": true, "detail": "مدل به «" + model + "» تغییر یافت.", "model": model})
	return nil
}

func (s *Server) llmModels(w http.ResponseWriter, r *http.Request, u *User) error {
	key := strings.TrimSpace(q(r, "api_key"))
	if key == "" {
		key = s.llm().Key
	}
	if key == "" {
		return Bad("کلید API را وارد یا ذخیره کنید.")
	}
	base := q(r, "base_url")
	if base == "" {
		base = s.llm().BaseURL
	}
	models, ms, err := s.llmModelsCall(r.Context(), key, base)
	if err != nil {
		return Bad("دریافت فهرست مدل‌ها انجام نشد: " + err.Error())
	}
	writeJSON(w, 200, H{"models": models, "latency_ms": ms})
	return nil
}

func (s *Server) llmTest(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		APIKey  string `json:"api_key"`
		BaseURL string `json:"base_url"`
		Model   string `json:"model"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	cur := s.llm()
	key := strings.TrimSpace(in.APIKey)
	if key == "" {
		key = cur.Key
	}
	if key == "" {
		return Bad("برای تست، کلید API را وارد کنید.")
	}
	base := strings.TrimSpace(in.BaseURL)
	if base == "" {
		base = cur.BaseURL
	}
	model := strings.TrimSpace(in.Model)
	if model == "" {
		model = cur.Model
	}
	out := H{"ok": false, "model": model, "base_url": base}
	models, mms, merr := s.llmModelsCall(r.Context(), key, base)
	if merr != nil {
		out["models_ok"] = false
		out["models_detail"] = merr.Error()
		out["models_latency_ms"] = mms
	} else {
		out["models_ok"] = true
		out["models"] = models
		out["models_latency_ms"] = mms
	}
	reply, cms, cerr := s.llmChatCall(r.Context(), key, base, model)
	out["chat_latency_ms"] = cms
	if cerr != nil {
		out["chat_ok"] = false
		detail := "اتصال به مدل «" + model + "» برقرار نشد: " + cerr.Error()
		if merr == nil {
			detail += " — کلید و آدرس درست است؛ نام مدل را از فهرست انتخاب کنید."
		}
		out["detail"] = detail
		writeJSON(w, 200, out)
		return nil
	}
	out["ok"] = true
	out["chat_ok"] = true
	out["reply"] = truncate(reply, 300)
	out["detail"] = "اتصال با موفقیت برقرار شد."
	writeJSON(w, 200, out)
	return nil
}