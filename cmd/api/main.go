package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/salhe123/EventBooking/application"
	"github.com/salhe123/EventBooking/config"
	httpapi "github.com/salhe123/EventBooking/delivery/http"
	"github.com/salhe123/EventBooking/docs"
	"github.com/salhe123/EventBooking/infrastructure/auth"
	"github.com/salhe123/EventBooking/infrastructure/postgres"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		log.Fatal(err)
	}

	tokens := auth.TokenIssuer{Secret: []byte(cfg.JWTSecret), TTL: cfg.TokenTTL}
	passwords := auth.PasswordHasher{}
	authSvc := &application.AuthService{DB: db, TX: db, Passwords: passwords, Tokens: tokens}
	events := &application.EventService{DB: db, TX: db}
	sales := &application.SalesService{DB: db, TX: db}
	payouts := &application.PayoutService{DB: db, TX: db}
	dash := &application.DashboardService{DB: db}
	admin := &application.AdminService{DB: db}

	if len(os.Args) > 1 && os.Args[1] == "seed" {
		if err := seedDemo(ctx, db, authSvc, events, sales, admin); err != nil {
			log.Fatal(err)
		}
		log.Print("demo data is ready")
		return
	}

	if err := authSvc.EnsureAdmin(ctx, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpapi.New(authSvc, events, sales, payouts, dash, admin, tokens, docs.OpenAPI, cfg.CORSOrigin).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("listening on %s", cfg.HTTPAddr)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		log.Print("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Fatal(err)
		}
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}
}
