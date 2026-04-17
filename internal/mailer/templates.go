package mailer

import (
	"embed"
	"html/template"
	"log"
)



type Templates struct {
	verify *template.Template
	reset  *template.Template
}

func NewTemplates(fs embed.FS) *Templates {
	t := &Templates{}

	var err error
	t.verify, err = template.ParseFS(fs, "templates/verify.en.html", "templates/verify.fr.html")
	if err != nil {
		log.Fatal("parse verify templates:", err)
	}

	t.reset, err = template.ParseFS(fs, "templates/reset.en.html", "templates/reset.fr.html")
	if err != nil {
		log.Fatal("parse reset templates:", err)
	}

	return t
}