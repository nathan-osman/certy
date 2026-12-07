package server

import (
	"context"
	"net/http"

	"github.com/a-h/templ"
)

type templRenderer struct {
	component templ.Component
}

func (t templRenderer) Render(w http.ResponseWriter) error {
	return t.component.Render(context.TODO(), w)
}

func (t templRenderer) WriteContentType(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
}
