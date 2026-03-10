package view

import (
	"bytes"
	"fmt"
	"html/template"
	"path/filepath"
)

type TemplateRepo struct {
	templates map[string]*template.Template
}

func NewTemplateRepo() *TemplateRepo {
	tr := &TemplateRepo{templates: make(map[string]*template.Template)}

	// Загружаем email шаблоны
	files, _ := filepath.Glob("templates/email/*.tmpl")
	for _, f := range files {
		name := filepath.Base(f)
		tr.templates["email/"+name] = template.Must(template.ParseFiles(f))
	}

	// То же самое для telegram
	files, _ = filepath.Glob("templates/telegram/*.tmpl")
	for _, f := range files {
		name := filepath.Base(f)
		tr.templates["telegram/"+name] = template.Must(template.ParseFiles(f))
	}

	return tr
}

func (tr *TemplateRepo) Render(channel, tmplName string, data map[string]interface{}) (string, error) {
	t, ok := tr.templates[channel+"/"+tmplName+".tmpl"]
	if !ok {
		return "", fmt.Errorf("template not found")
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}
