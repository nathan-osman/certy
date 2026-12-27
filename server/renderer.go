package server

import (
	"context"
	"net/http"

	"github.com/a-h/templ"
	"github.com/nathan-osman/certy/storage"
	"github.com/nathan-osman/certy/templates/util"
)

type templRenderer struct {
	component templ.Component
	cert      *storage.Certificate
}

func (t templRenderer) Render(w http.ResponseWriter) error {
	return t.component.Render(
		context.WithValue(context.Background(), util.CertKey{}, t.cert),
		w,
	)
}

func (t templRenderer) WriteContentType(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
}
