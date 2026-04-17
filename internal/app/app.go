// internal/app/app.go
package app

import (
	"log/slog"

	"github.com/Zanned-Amir/go-auth-service/internal/config"
	"github.com/Zanned-Amir/go-auth-service/internal/db"
	"github.com/Zanned-Amir/go-auth-service/internal/mailer"
	"github.com/Zanned-Amir/go-auth-service/internal/worker"
)

type App struct {
	Config *config.Config
	Log    *slog.Logger
	Mailer *mailer.Mailer
	Worker worker.Queue
	// DB
	DB *db.Queries
}

func New(
	cfg *config.Config,
	log *slog.Logger,
	mailer *mailer.Mailer,
	worker worker.Queue,
	db *db.Queries,

) *App {
	return &App{
		Config: cfg,
		Log:    log,
		Mailer: mailer,
		Worker: worker,
		DB:     db,
	}
}
