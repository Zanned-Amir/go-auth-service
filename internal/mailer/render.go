package mailer

import (
	"bytes"
)

func (t *Templates) RenderVerify(lang string, data VerifyData) (string, error) {
	name := "templates/verify." + lang + ".html"
	var buf bytes.Buffer
	if err := t.verify.ExecuteTemplate(&buf, name, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func (t *Templates) RenderReset(lang string, data ResetData) (string, error) {
	name := "templates/reset." + lang + ".html"
	var buf bytes.Buffer
	if err := t.reset.ExecuteTemplate(&buf, name, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
