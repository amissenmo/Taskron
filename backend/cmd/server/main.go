// Command server runs the CRM API (and serves the built Angular app when ./web exists).
//
//	server                 run migrations, then serve
//	server -seed           also load demo data into an empty database
//	server -create-admin   create the first super admin from ADMIN_USERNAME / ADMIN_PASSWORD, then exit
package main

import (
	"context"
	"errors"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"crm/internal/app"
	"crm/migrations"
)

func main() {
	seed := flag.Bool("seed", false, "load demo data into an empty database")
	createAdmin := flag.Bool("create-admin", false, "create the first super admin from env and exit")
	envFile := flag.String("env", ".env", "path of the .env file")
	flag.Parse()
	app.LoadEnvFile(*envFile)
	cfg := app.LoadConfig()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := app.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		app.Fatal("database connection failed", err)
	}
	defer db.Close()
	if err := app.Migrate(ctx, db, migrations.FS); err != nil {
		app.Fatal("migration failed", err)
	}
	if err := app.RenumberSubtasks(ctx, db); err != nil {
		app.Fatal("subtask key migration failed", err)
	}
	srv := app.NewServer(cfg, db)
	go srv.StartHealthScheduler(ctx)
	go srv.StartReportScheduler(ctx)
	if *createAdmin {
		if err := app.CreateAdmin(ctx, srv); err != nil {
			app.Fatal("create admin", err)
		}
		return
	}
	if *seed {
		if err := app.Seed(ctx, srv); err != nil {
			app.Log("seed skipped", "reason", err.Error())
		} else {
			app.Log("demo data loaded", "password", app.DemoPassword)
		}
	}
	hs := &http.Server{Addr: cfg.Addr, Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout: 60 * time.Second, WriteTimeout: 120 * time.Second, IdleTimeout: 120 * time.Second}
	go func() {
		app.Log("listening", "addr", cfg.Addr)
		if err := hs.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			app.Fatal("http server", err)
		}
	}()
	<-ctx.Done()
	shut, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	hs.Shutdown(shut)
}
