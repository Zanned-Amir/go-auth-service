package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string `validate:"required,url"`
	Port        string `validate:"required"`
	JWTSecret   string `validate:"required,min=32"`
	Env         string `validate:"required,oneof=development staging production"`

	// Email
	SMTPHost string `validate:"required"`
	SMTPPort int    `validate:"required,gt=0"`
	SMTPUser string `validate:"required"`
	SMTPPass string `validate:"required"`
	MailFrom string `validate:"required,email"`

	RedisAddr     string `validate:"required"`
	RedisPassword string
	RedisDB       int    `validate:"gte=0,lte=15"`
	QueueMode     string `validate:"required,oneof=redis channel"`
}

func Load() *Config {
	// Load .env if not in production
	if env := os.Getenv("ENV"); env != "production" {
		godotenv.Load()
	}

	smtpPort, _ := strconv.Atoi(os.Getenv("SMTP_PORT"))
	redisDB, _ := strconv.Atoi(os.Getenv("REDIS_DB"))
	queueMode := os.Getenv("QUEUE_MODE")

	cfg := &Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        os.Getenv("PORT"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		Env:         os.Getenv("ENV"),

		SMTPHost: os.Getenv("SMTP_HOST"),
		SMTPPort: smtpPort,
		SMTPUser: os.Getenv("SMTP_USER"),
		SMTPPass: os.Getenv("SMTP_PASS"),
		MailFrom: os.Getenv("MAIL_FROM"),

		RedisAddr:     os.Getenv("REDIS_ADDR"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RedisDB:       redisDB,
		QueueMode:     queueMode,
	}

	if err := cfg.Validate(); err != nil {
		panic("failed to load config: " + err.Error())
	}

	return cfg
}

func (c *Config) Validate() error {
	validate := validator.New()
	if err := validate.Struct(c); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	// Optional business‑rule validations
	if c.QueueMode == "redis" && c.RedisAddr == "" {
		return fmt.Errorf("queue_mode=redis but redis_addr is empty")
	}
	return nil
}
