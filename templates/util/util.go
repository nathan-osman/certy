package util

import (
	"context"
	"fmt"
	"reflect"

	"github.com/nathan-osman/certy/storage"
)

// CertKey provides the context key for retrieving the certificate.
type CertKey struct{}

// Cert returns the *storage.Certificate from the current context.
func Cert(ctx context.Context) *storage.Certificate {
	return ctx.Value(CertKey{}).(*storage.Certificate)
}

// FormKey provides the context key for retrieving the form.
type FormKey struct{}

const (
	DateFormat = "2006-01-02 3:04 PM"
)

// Field returns the value of the provided field in the form as a string.
func Field(ctx context.Context, name string) string {
	vV := reflect.ValueOf(ctx.Value(FormKey{}))
	if vV.Kind() != reflect.Pointer {
		return ""
	}
	vV = vV.Elem()
	if vV.Kind() != reflect.Struct {
		return ""
	}
	vField := vV.FieldByName(name)
	if vField.Kind() == reflect.Bool && !vField.Interface().(bool) {
		return ""
	}
	return fmt.Sprint(vField.Interface())
}
