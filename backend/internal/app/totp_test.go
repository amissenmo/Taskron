package app

import (
	"strings"
	"testing"
	"time"
)

func TestTOTPSecretAndVerify(t *testing.T) {
	secret, err := generateTOTPSecret()
	if err != nil {
		t.Fatalf("generateTOTPSecret error: %v", err)
	}
	if len(secret) < 16 {
		t.Fatalf("secret too short: %q", secret)
	}
	now := time.Unix(1700000000, 0)
	code, err := computeTOTPCode(secret, now)
	if err != nil {
		t.Fatalf("computeTOTPCode error: %v", err)
	}
	if len(code) != 6 {
		t.Fatalf("expected 6 digit code, got %q", code)
	}
	if !verifyTOTPCode(secret, code, now) {
		t.Fatalf("expected code %q to verify at same time", code)
	}
	if !verifyTOTPCode(secret, code, now.Add(25*time.Second)) {
		t.Fatalf("expected code %q to verify within drift window", code)
	}
	if verifyTOTPCode(secret, "000000", now) && code != "000000" {
		t.Fatalf("expected invalid code to fail verification")
	}
	uri := buildOTPAuthURI("Taskron", "admin", secret)
	if !strings.HasPrefix(uri, "otpauth://totp/Taskron:admin?") || !strings.Contains(uri, "secret="+secret) {
		t.Fatalf("unexpected otpauth URI: %s", uri)
	}
}
