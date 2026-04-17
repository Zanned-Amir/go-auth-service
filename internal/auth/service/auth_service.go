package service

import (
	"github.com/Zanned-Amir/go-auth-service/internal/app"
	"github.com/Zanned-Amir/go-auth-service/internal/config"
	"github.com/Zanned-Amir/go-auth-service/internal/db"
	"github.com/Zanned-Amir/go-auth-service/internal/mailer"
	"github.com/Zanned-Amir/go-auth-service/internal/worker"
	"log/slog"
)

type AuthService struct {
	cfg    *config.Config
	log    *slog.Logger
	db     *db.Queries
	mailer *mailer.Mailer
	worker worker.Queue
}

func NewAuthService(a *app.App) *AuthService {
	return &AuthService{
		cfg:    a.Config,
		log:    a.Log,
		db:     a.DB,
		mailer: a.Mailer,
		worker: a.Worker,
	}
}
