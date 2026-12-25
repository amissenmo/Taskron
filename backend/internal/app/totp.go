package app

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"database/sql"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const totpPeriod = 30
const totpDigits = 6
const totpRecoveryCount = 8

func (s *Server) ensureTOTPTable(ctx context.Context) error {
	_, err := dbExec(ctx, s.DB, `CREATE TABLE IF NOT EXISTS user_totp (
		user_id BIGINT PRIMARY KEY,
		secret VARCHAR(128) NOT NULL DEFAULT '',
		enabled TINYINT(1) NOT NULL DEFAULT 0,
		recovery_hashes TEXT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

func generateTOTPSecret() (string, error) {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b), nil
}

func computeTOTPCode(secret string, at time.Time) (string, error) {
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(clean)
	if err != nil {
		return "", err
	}
	counter := uint64(at.Unix() / totpPeriod)
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(buf[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	code := (uint32(sum[offset]&0x7f) << 24) |
		(uint32(sum[offset+1]) << 16) |
		(uint32(sum[offset+2]) << 8) |
		uint32(sum[offset+3])
	mod := uint32(math.Pow10(totpDigits))
	return fmt.Sprintf("%0*d", totpDigits, code%mod), nil
}

func verifyTOTPCode(secret, code string, now time.Time) bool {
	c := strings.TrimSpace(strings.ReplaceAll(code, " ", ""))
	if len(c) != totpDigits {
		return false
	}
	for _, drift := range []int{-1, 0, 1} {
		expected, err := computeTOTPCode(secret, now.Add(time.Duration(drift*totpPeriod)*time.Second))
		if err == nil && hmac.Equal([]byte(expected), []byte(c)) {
			return true
		}
	}
	return false
}

func buildOTPAuthURI(issuer, account, secret string) string {
	label := url.PathEscape(issuer + ":" + account)
	q := url.Values{}
	q.Set("secret", secret)
	q.Set("issuer", issuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", "6")
	q.Set("period", "30")
	return "otpauth://totp/" + label + "?" + q.Encode()
}

func hashRecoveryCode(code string) string {
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
	sum := sha256.Sum256([]byte("taskron-totp:" + clean))
	return hex.EncodeToString(sum[:])
}

func generateRecoveryCodes(n int) ([]string, []string, error) {
	plain := make([]string, 0, n)
	hashes := make([]string, 0, n)
	for i := 0; i < n; i++ {
		b := make([]byte, 5)
		if _, err := rand.Read(b); err != nil {
			return nil, nil, err
		}
		raw := strings.ToUpper(hex.EncodeToString(b))
		formatted := raw[:5] + "-" + raw[5:]
		plain = append(plain, formatted)
		hashes = append(hashes, hashRecoveryCode(formatted))
	}
	return plain, hashes, nil
}

func (s *Server) getTOTPRecord(ctx context.Context, userID int64) (secret string, enabled bool, recovery []string, err error) {
	if err = s.ensureTOTPTable(ctx); err != nil {
		return "", false, nil, err
	}
	var en int
	var rawRec sql.NullString
	err = dbQueryRow(ctx, s.DB, `SELECT secret, enabled, recovery_hashes FROM user_totp WHERE user_id=?/*$1*/`, userID).Scan(&secret, &en, &rawRec)
	if err == sql.ErrNoRows {
		return "", false, nil, nil
	}
	if err != nil {
		return "", false, nil, err
	}
	enabled = en == 1 && secret != ""
	if rawRec.Valid && strings.TrimSpace(rawRec.String) != "" {
		_ = json.Unmarshal([]byte(rawRec.String), &recovery)
	}
	return secret, enabled, recovery, nil
}

func (s *Server) verifyUserTOTPOrRecovery(ctx context.Context, userID int64, code string) (ok bool, usedRecovery bool, err error) {
	secret, enabled, hashes, err := s.getTOTPRecord(ctx, userID)
	if err != nil || !enabled {
		return false, false, err
	}
	if verifyTOTPCode(secret, code, time.Now()) {
		return true, false, nil
	}
	h := hashRecoveryCode(code)
	for i, existing := range hashes {
		if hmac.Equal([]byte(existing), []byte(h)) {
			next := append(append([]string{}, hashes[:i]...), hashes[i+1:]...)
			b, _ := json.Marshal(next)
			_, _ = dbExec(ctx, s.DB, `UPDATE user_totp SET recovery_hashes=?/*$2*/, updated_at=now() WHERE user_id=?/*$1*/`, userID, string(b))
			return true, true, nil
		}
	}
	return false, false, nil
}

func (s *Server) totpStatus(w http.ResponseWriter, r *http.Request, u *User) error {
	_, enabled, hashes, err := s.getTOTPRecord(r.Context(), u.ID)
	if err != nil {
		return err
	}
	writeJSON(w, 200, H{"enabled": enabled, "recovery_left": len(hashes)})
	return nil
}

func (s *Server) totpSetup(w http.ResponseWriter, r *http.Request, u *User) error {
	if err := s.ensureTOTPTable(r.Context()); err != nil {
		return err
	}
	secret, err := generateTOTPSecret()
	if err != nil {
		return err
	}
	_, err = dbExec(r.Context(), s.DB, `INSERT INTO user_totp(user_id, secret, enabled, recovery_hashes)
		VALUES (?/*$1*/, ?/*$2*/, 0, '[]')
		ON DUPLICATE KEY UPDATE secret=?/*$2*/, enabled=0, recovery_hashes='[]', updated_at=now()`, u.ID, secret)
	if err != nil {
		return err
	}
	uri := buildOTPAuthURI("Taskron", u.Username, secret)
	writeJSON(w, 200, H{"secret": secret, "otpauth_url": uri})
	return nil
}

func (s *Server) totpEnable(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Code string `json:"code"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	secret, _, _, err := s.getTOTPRecord(r.Context(), u.ID)
	if err != nil {
		return err
	}
	if secret == "" {
		return Bad("ابتدا راه‌اندازی تایید دومرحله‌ای را شروع کنید.")
	}
	if !verifyTOTPCode(secret, in.Code, time.Now()) {
		return Bad("کد ۶ رقمی نادرست یا منقضی شده است.")
	}
	plain, hashes, err := generateRecoveryCodes(totpRecoveryCount)
	if err != nil {
		return err
	}
	hb, _ := json.Marshal(hashes)
	_, err = dbExec(r.Context(), s.DB, `UPDATE user_totp SET enabled=1, recovery_hashes=?/*$2*/, updated_at=now() WHERE user_id=?/*$1*/`, u.ID, string(hb))
	if err != nil {
		return err
	}
	s.audit(r, u, "auth", "فعال‌سازی 2FA", "user", u.Username, "")
	writeJSON(w, 200, H{"enabled": true, "recovery_codes": plain, "detail": "تایید دومرحله‌ای فعال شد. کدهای بازیابی را در جای امن نگه دارید."})
	return nil
}

func (s *Server) totpDisable(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Code string `json:"code"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	_, enabled, _, err := s.getTOTPRecord(r.Context(), u.ID)
	if err != nil {
		return err
	}
	if !enabled {
		writeJSON(w, 200, H{"enabled": false, "detail": "تایید دومرحله‌ای از قبل غیرفعال است."})
		return nil
	}
	ok, _, err := s.verifyUserTOTPOrRecovery(r.Context(), u.ID, in.Code)
	if err != nil {
		return err
	}
	if !ok {
		return Bad("کد ۶ رقمی یا کد بازیابی نادرست است.")
	}
	_, err = dbExec(r.Context(), s.DB, `UPDATE user_totp SET enabled=0, secret='', recovery_hashes='[]', updated_at=now() WHERE user_id=?/*$1*/`, u.ID)
	if err != nil {
		return err
	}
	s.audit(r, u, "auth", "غیرفعال‌سازی 2FA", "user", u.Username, "")
	writeJSON(w, 200, H{"enabled": false, "detail": "تایید دومرحله‌ای غیرفعال شد."})
	return nil
}
