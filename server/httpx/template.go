package httpx

import (
	"html/template"
	"io"

	"github.com/labstack/echo/v5"
)

type Template struct {
	template *template.Template
	suffix   string
}

func NewTemplate(dir, suffix string) *Template {
	return &Template{
		template: template.Must(template.ParseGlob(dir)),
		suffix:   suffix,
	}
}

func (t *Template) Render(_ *echo.Context, w io.Writer, name string, data any) error {
	return t.template.ExecuteTemplate(w, name+t.suffix, data)
}
