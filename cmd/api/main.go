package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/Zanned-Amir/go-auth-service/internal/app"
	"github.com/Zanned-Amir/go-auth-service/internal/bootstrap"
	"github.com/Zanned-Amir/go-auth-service/internal/config"
	"github.com/Zanned-Amir/go-auth-service/internal/db"
	"github.com/Zanned-Amir/go-auth-service/internal/logger"
	"github.com/Zanned-Amir/go-auth-service/internal/mailer"
	"github.com/Zanned-Amir/go-auth-service/internal/middleware"
	"github.com/Zanned-Amir/go-auth-service/internal/routes"
	"github.com/Zanned-Amir/go-auth-service/internal/worker"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func main() {
	cfg := config.Load()
	log := logger.NewLogger(cfg.Env == "production")

	log.Info("starting server",
		"env", cfg.Env,
		"port", cfg.Port,
		"queue_mode", cfg.QueueMode,
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dbx, err := sqlx.Connect("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer dbx.Close()

	queries := db.New(dbx)

	m := mailer.New(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.MailFrom)
	i18nSvc := mailer.NewI18n(mailer.FS)
	tmplSvc := mailer.NewTemplates(mailer.FS)

	q := worker.NewQueue(
		cfg.QueueMode,
		worker.RedisConfig{
			Addr:        cfg.RedisAddr,
			Password:    cfg.RedisPassword,
			DB:          cfg.RedisDB,
			Concurrency: 10,
		},
		worker.Deps{
			Mailer:    m,
			Templates: tmplSvc,
			I18n:      i18nSvc,
		},
	)

	if err := q.Start(ctx); err != nil {
		log.Error("failed to start queue", "error", err)
		os.Exit(1)
	}
	defer q.Shutdown()

	a := app.New(cfg, log, m, q, queries)
	container := bootstrap.New(a)

	r := gin.Default()
	r.Use(middleware.Logger(log))

	api := r.Group("/api/v1")
	routes.RegisterRoutes(api, container)

	go func() {
		if err := r.Run(":" + cfg.Port); err != nil {
			log.Error("failed to start server", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	cancel()
	log.Info("server stopped")
}
