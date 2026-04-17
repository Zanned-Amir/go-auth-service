package service

import (
	"log/slog"

	"github.com/Zanned-Amir/go-auth-service/internal/config"
)

type AppService struct {
	cfg *config.Config
	log *slog.Logger
}

func NewAppService(cfg *config.Config, log *slog.Logger) *AppService {
	return &AppService{
		cfg: cfg,
		log: log,
	}
}
