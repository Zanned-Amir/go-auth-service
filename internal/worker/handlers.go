package worker

import (
	"context"
	"encoding/json"
	"github.com/Zanned-Amir/go-auth-service/internal/mailer"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func EmailHandler(m *mailer.Mailer, t *mailer.Templates, i18nSvc *mailer.I18n) Handler {
	return func(ctx context.Context, job Job) error {
		payload, err := job.Payload()
		if err != nil {
			return err
		}

		var j EmailJob
		if err := json.Unmarshal(payload, &j); err != nil {
			return err
		}

		loc := i18nSvc.Localizer(j.Locale)

		var subject string
		var body string

		switch j.Template {
		case TemplateVerify:
			subject = loc.MustLocalize(&i18n.LocalizeConfig{MessageID: "VerifySubject"})

			body, err = t.RenderVerify(j.Locale, mailer.VerifyData{
				Name:  asString(j.Data["name"]),
				Email: asString(j.Data["email"]),
				URL:   asString(j.Data["url"]),
			})
			if err != nil {
				return err
			}

		case TemplateReset:
			subject = loc.MustLocalize(&i18n.LocalizeConfig{MessageID: "ResetSubject"})

			body, err = t.RenderReset(j.Locale, mailer.ResetData{
				Email: asString(j.Data["email"]),
				URL:   asString(j.Data["url"]),
			})
			if err != nil {
				return err
			}

		default:
			return nil
		}

		return m.Send(j.To, subject, body)
	}
}

func SMSHandler() Handler {
	return func(ctx context.Context, job Job) error {
		payload, _ := job.Payload()
		var j SMSJob
		json.Unmarshal(payload, &j)
		// plug in Twilio here
		return nil
	}
}

func PushHandler() Handler {
	return func(ctx context.Context, job Job) error {
		payload, _ := job.Payload()
		var j PushJob
		json.Unmarshal(payload, &j)
		// plug in Firebase FCM here
		return nil
	}
}

func WebhookHandler() Handler {
	return func(ctx context.Context, job Job) error {
		payload, _ := job.Payload()
		var j WebhookJob
		json.Unmarshal(payload, &j)
		// plug in HTTP client here

		return nil
	}
}

func asString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
