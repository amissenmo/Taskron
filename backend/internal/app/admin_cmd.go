package app

import (
	"context"
	"fmt"
	"os"
)

func Log(msg string, kv ...any) { logger.Info(msg, kv...) }

func Fatal(msg string, err error) {
	logger.Error(msg, "err", err)
	os.Exit(1)
}

// CreateAdmin makes the first super admin (idempotent) from ADMIN_USERNAME / ADMIN_PASSWORD.
func CreateAdmin(ctx context.Context, s *Server) error {
	username := env("ADMIN_USERNAME", "admin")
	password := os.Getenv("ADMIN_PASSWORD")
	var n int
	dbQueryRow(ctx, s.DB, `SELECT count(*) FROM users WHERE username=?/*$1*/`, username).Scan(&n)
	if n > 0 {
		Log("admin already exists", "username", username)
		return nil
	}
	if m := validPassword(password); m != "" {
		return fmt.Errorf("ADMIN_PASSWORD: %s", m)
	}
	_, err := dbExec(ctx, s.DB, `INSERT INTO users(username, password_hash, full_name, role) VALUES (?/*$1*/,?/*$2*/,'مدیر ارشد پلتفرم','super_admin')`, username, hashPassword(password))
	if err == nil {
		Log("super admin created", "username", username)
	}
	return err
}
