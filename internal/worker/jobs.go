package worker

import "encoding/json"

type Job interface {
    Type()    string
    Payload() ([]byte, error)
}

// ─── Email ────────────────────────────────────────────
type TemplateName string

const (
	TemplateVerify  TemplateName = "verify"
	TemplateReset   TemplateName = "reset"
	TemplateWelcome TemplateName = "welcome"
)

type EmailJob struct {
	To       string                 `json:"to"`
	Locale   string                 `json:"locale"`
	Template TemplateName           `json:"template"`
	Data     map[string]any         `json:"data"`
	Subject  string                 `json:"subject,omitempty"`
}
func (e EmailJob) Type() string              { return "email" }
func (e EmailJob) Payload() ([]byte, error)  { return json.Marshal(e) }

// ─── SMS ─────────────────────────────────────────────
type SMSJob struct {
    Phone   string `json:"phone"`
    Message string `json:"message"`
}
func (s SMSJob) Type() string              { return "sms" }
func (s SMSJob) Payload() ([]byte, error)  { return json.Marshal(s) }

// ─── Push Notification ────────────────────────────────
type PushJob struct {
    DeviceToken string `json:"device_token"`
    Title       string `json:"title"`
    Message     string `json:"message"`
}
func (p PushJob) Type() string              { return "push" }
func (p PushJob) Payload() ([]byte, error)  { return json.Marshal(p) }

// ─── Webhook ──────────────────────────────────────────
type WebhookJob struct {
    URL     string `json:"url"`
    Body    string `json:"body"`
}
func (wh WebhookJob) Type() string              { return "webhook" }
func (wh WebhookJob) Payload() ([]byte, error)  { return json.Marshal(wh) }