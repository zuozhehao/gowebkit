package httpx

import (
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"os"

	"github.com/labstack/echo/v5"
)

type Template struct {
	tmpl   *template.Template
	suffix string
}

func NewTemplate(pattern, suffix string) *Template {
	return NewTemplateFS(os.DirFS("."), pattern, suffix)
}

func NewTemplateFS(fs fs.FS, pattern, suffix string) *Template {
	tmpl, err := template.ParseFS(fs, pattern)
	if err != nil {
		panic(fmt.Errorf("httpx: parse template fs: %w", err))
	}

	return &Template{tmpl: tmpl, suffix: suffix}
}

func (t *Template) Render(_ *echo.Context, w io.Writer, name string, data any) error {
	if t == nil || t.tmpl == nil {
		return fmt.Errorf("template renderer is nil")
	}

	fullName := name + t.suffix
	if err := t.tmpl.ExecuteTemplate(w, fullName, data); err != nil {
		return fmt.Errorf("render template %q: %w", fullName, err)
	}

	return nil
}
