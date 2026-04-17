package worker

import (
	"github.com/Zanned-Amir/go-auth-service/internal/mailer"
)

type Deps struct {
	Mailer    *mailer.Mailer
	Templates *mailer.Templates
	I18n      *mailer.I18n
}

func NewQueue(mode string, cfg RedisConfig, deps Deps) Queue {

	if mode == "redis" {
		q := NewRedisQueue(cfg)
		q.Register("email", EmailHandler(deps.Mailer, deps.Templates, deps.I18n))
		q.Register("sms", SMSHandler())
		q.Register("push", PushHandler())
		q.Register("webhook", WebhookHandler())
		return q
	}

	q := NewChannelQueue(100, 3)
	q.Register("email", EmailHandler(deps.Mailer, deps.Templates, deps.I18n))
	q.Register("sms", SMSHandler())
	q.Register("push", PushHandler())
	q.Register("webhook", WebhookHandler())
	return q
}
