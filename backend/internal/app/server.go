package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

var logger = slog.New(slog.NewTextHandler(os.Stdout, nil))

type Config struct {
	Addr          string
	DatabaseURL   string
	JWTSecret     []byte
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
	CompanyName   string
	WebDir        string // built Angular app; served by the binary when present
	CORSOrigins   []string
	GapGPTKey     string
	GapGPTBaseURL string
	GapGPTModel   string
	MaxLoginFails int
	LockMinutes   int
	ExportMaxRows int
}

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil {
		return v
	}
	return def
}

// LoadEnvFile reads KEY=VALUE lines from a .env file without overriding real environment variables.
func LoadEnvFile(path string) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
			continue
		}
		kv := strings.SplitN(line, "=", 2)
		k := strings.TrimSpace(kv[0])
		v := strings.Trim(strings.TrimSpace(kv[1]), `"'`)
		if _, ok := os.LookupEnv(k); !ok {
			os.Setenv(k, v)
		}
	}
}

// databaseURL returns a MySQL DSN. An explicit DATABASE_URL wins; otherwise
// connection settings are assembled from DB_* environment variables or .env.
func databaseURL() string {
	if v := env("DATABASE_URL", ""); v != "" {
		return v
	}
	name := env("DB_NAME", "crm")
	user := env("DB_USER", "crm")
	pass := os.Getenv("DB_PASSWORD")
	host := env("DB_HOST", "localhost")
	port := env("DB_PORT", "3306")
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&multiStatements=true&charset=utf8mb4&loc=Asia%%2FTehran&time_zone=%%27%%2B03%%3A30%%27", user, pass, host, port, name)
}

func LoadConfig() Config {
	secret := env("JWT_SECRET", "")
	if len(secret) < 32 {
		logger.Warn("JWT_SECRET is missing or shorter than 32 chars; using an insecure development secret")
		secret = "dev-only-insecure-secret-change-me-0123456789"
	}
	var origins []string
	for _, o := range strings.Split(env("CORS_ORIGINS", "http://localhost:4200"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, o)
		}
	}
	return Config{
		Addr:          env("ADDR", ":8080"),
		DatabaseURL:   databaseURL(),
		JWTSecret:     []byte(secret),
		AccessTTL:     time.Duration(envInt("JWT_ACCESS_MINUTES", 60)) * time.Minute,
		RefreshTTL:    time.Duration(envInt("JWT_REFRESH_HOURS", 12)) * time.Hour,
		CompanyName:   env("COMPANY_NAME", "Taskron"),
		WebDir:        env("WEB_DIR", "./web"),
		CORSOrigins:   origins,
		GapGPTKey:     env("GAPGPT_API_KEY", ""),
		GapGPTBaseURL: strings.TrimRight(env("GAPGPT_BASE_URL", "https://api.gapgpt.ir/v1"), "/"),
		GapGPTModel:   env("GAPGPT_MODEL", "gpt-4o-mini"),
		MaxLoginFails: envInt("LOGIN_MAX_ATTEMPTS", 5),
		LockMinutes:   envInt("LOGIN_LOCK_MINUTES", 15),
		ExportMaxRows: envInt("EXPORT_MAX_ROWS", 100000),
	}
}

type Server struct {
	Cfg        Config
	DB         *sql.DB
	Routes     []RouteInfo
	router     chi.Router
	routerRoot http.Handler
	http       *http.Client
	llmMu      sync.RWMutex
	llmCfg     llmSettings
}

// RouteInfo is what the super admin sees on the API page and can test.
type RouteInfo struct {
	Method  string   `json:"method"`
	Path    string   `json:"path"`
	Group   string   `json:"group"`
	Title   string   `json:"title"`
	Roles   []string `json:"roles"`
	Sample  string   `json:"sample,omitempty"` // sample JSON body
	Public  bool     `json:"public"`
	Exports bool     `json:"exports"`
}

type HandlerFunc func(w http.ResponseWriter, r *http.Request, u *User) error

type ctxKey int

const (
	userKey    ctxKey = 1
	auditedKey ctxKey = 2
)

func NewServer(cfg Config, db *sql.DB) *Server {
	s := &Server{Cfg: cfg, DB: db, http: &http.Client{Timeout: 40 * time.Second},
		llmCfg: llmSettings{Key: cfg.GapGPTKey, BaseURL: cfg.GapGPTBaseURL, Model: cfg.GapGPTModel}}
	if db != nil { // settings saved by the super admin override the .env defaults
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		s.LoadRuntimeSettings(ctx)
		cancel()
	}
	r := chi.NewRouter()
	r.Use(middleware.RealIP, middleware.RequestID, recoverer, s.cors, securityHeaders)
	r.Use(middleware.Compress(5, "application/json", "text/html", "text/css", "application/javascript"))
	api := chi.NewRouter()
	s.router = api
	s.registerRoutes()
	r.Mount("/api", api)
	s.mountStatic(r)
	s.routerRoot = r
	return s
}

func (s *Server) Handler() http.Handler { return s.routerRoot }

// route registers an endpoint with its roles; it is listed on the super admin API page automatically.
func (s *Server) route(method, path, group, title string, roles []string, h HandlerFunc, opts ...func(*RouteInfo)) {
	info := RouteInfo{Method: method, Path: "/api" + path, Group: group, Title: title, Roles: roles}
	for _, o := range opts {
		o(&info)
	}
	s.Routes = append(s.Routes, info)
	s.router.Method(method, path, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, err := s.authenticate(r)
		if err != nil {
			writeErr(w, err)
			return
		}
		if !allowed(u, roles) {
			writeErr(w, ErrForbidden)
			return
		}
		audited := false
		r = r.WithContext(context.WithValue(context.WithValue(r.Context(), userKey, u), auditedKey, &audited))
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		err = h(rec, r, u)
		if err != nil {
			writeErr(rec, err)
		}
		if method != http.MethodGet && rec.status < 400 && !audited {
			s.auditReq(r, u, group, title, rec.status)
		}
	}))
}

func (s *Server) public(method, path, group, title string, h func(w http.ResponseWriter, r *http.Request) error, opts ...func(*RouteInfo)) {
	info := RouteInfo{Method: method, Path: "/api" + path, Group: group, Title: title, Public: true}
	for _, o := range opts {
		o(&info)
	}
	s.Routes = append(s.Routes, info)
	s.router.Method(method, path, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			writeErr(w, err)
		}
	}))
}

func sample(js string) func(*RouteInfo) { return func(i *RouteInfo) { i.Sample = js } }
func exports(i *RouteInfo)              { i.Exports = true }

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) { r.status = code; r.ResponseWriter.WriteHeader(code) }

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic", "err", rec, "path", r.URL.Path)
				writeJSON(w, 500, H{"detail": "خطای داخلی سرور."})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-XSS-Protection", "1; mode=block")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Content-Security-Policy", "frame-ancestors 'none'; base-uri 'self'; object-src 'none'")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
			h.Set("Pragma", "no-cache")
		}
		if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		// Redirect www.taskron.ir to canonical taskron.ir without affecting localhost/subdomains.
		if strings.EqualFold(r.Host, "www.taskron.ir") {
			target := "https://taskron.ir" + r.URL.RequestURI()
			http.Redirect(w, r, target, http.StatusMovedPermanently)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && contains(s.Cfg.CORSOrigins, origin) {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Vary", "Origin")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Inbox-For")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
			h.Set("Access-Control-Expose-Headers", "Content-Disposition")
			if r.Method == http.MethodOptions {
				w.WriteHeader(204)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// mountStatic serves the Angular build (index.html fallback for client-side routes).
func (s *Server) mountStatic(r chi.Router) {
	dir := s.Cfg.WebDir
	index := filepath.Join(dir, "index.html")
	fs := http.FileServer(http.Dir(dir))
	r.Get("/robots.txt", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write([]byte("User-agent: *\nAllow: /login\nSitemap: https://taskron.ir/sitemap.xml\n"))
	})
	r.Get("/.well-known/security.txt", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write([]byte("Contact: mailto:security@taskron.ir\nPreferred-Languages: fa, en\nCanonical: https://taskron.ir/.well-known/security.txt\n"))
	})
	r.Get("/sitemap.xml", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>https://taskron.ir/</loc></url><url><loc>https://taskron.ir/login</loc></url></urlset>`))
	})
	r.Get("/*", func(w http.ResponseWriter, req *http.Request) {
		if _, err := os.Stat(index); err != nil {
			writeJSON(w, 200, H{"service": "crm-api", "detail": "فرانت‌اند ساخته نشده است؛ API روی /api در دسترس است."})
			return
		}
		p := filepath.Join(dir, filepath.Clean("/"+req.URL.Path))
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			if strings.Contains(req.URL.Path, ".") && !strings.HasSuffix(req.URL.Path, ".html") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			fs.ServeHTTP(w, req)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, req, index)
	})
}

func isPrivateIP(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return true
	}
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast()
}

func clientIP(r *http.Request) string {
	for _, h := range []string{"CF-Connecting-IP", "True-Client-IP", "X-Real-IP"} {
		if v := strings.TrimSpace(r.Header.Get(h)); v != "" && !isPrivateIP(v) {
			return v
		}
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		for _, p := range parts {
			cand := strings.TrimSpace(p)
			if cand != "" && !isPrivateIP(cand) {
				return cand
			}
		}
		if first := strings.TrimSpace(parts[0]); first != "" {
			return first
		}
	}
	if xrip := strings.TrimSpace(r.Header.Get("X-Real-IP")); xrip != "" {
		return xrip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
