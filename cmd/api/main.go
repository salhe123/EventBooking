package main

import (
	"context"
	"log"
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

	router := httpapi.New(authSvc, events, sales, payouts, dash, admin, tokens, docs.OpenAPI, cfg.CORSOrigin).Router()
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("listening on %s", cfg.HTTPAddr)
		serverErr <- router.Run(cfg.HTTPAddr)
	}()

	select {
	case <-ctx.Done():
		log.Print("shutting down")
		time.Sleep(200 * time.Millisecond)
	case err := <-serverErr:
		log.Fatal(err)
	}
}
