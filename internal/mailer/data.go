package mailer

type VerifyData struct {
	URL   string
	Email string
	Name  string
}

type ResetData struct {
	URL   string
	Email string
}
