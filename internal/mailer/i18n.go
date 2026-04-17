package mailer

import (
	"embed"
	"log"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
)

type I18n struct {
    bundle *i18n.Bundle
}

func NewI18n(fs embed.FS) *I18n {
    bundle := i18n.NewBundle(language.English)
    bundle.RegisterUnmarshalFunc("yaml", yaml.Unmarshal)

  
    files, _ := fs.ReadDir("locales")
    for _, f := range files {
        data, _ := fs.ReadFile("locales/" + f.Name())
        _, err := bundle.ParseMessageFileBytes(data, f.Name())
        if err != nil {
            log.Printf("parse locale %s: %v", f.Name(), err)
        }
    }

    return &I18n{bundle: bundle}
}

func (i *I18n) Localizer(lang string) *i18n.Localizer {
    tag, _ := language.Parse(lang)
    return i18n.NewLocalizer(i.bundle, tag.String())
}