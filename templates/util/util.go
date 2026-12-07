package util

import (
	"fmt"
	"reflect"
)

const (
	DateFormat = "2006-01-02 3:04 PM"
)

// Field returns the value of the provided field in the provided struct as a
// string.
func Field(v any, name string) string {
	vV := reflect.ValueOf(v)
	if vV.Kind() != reflect.Pointer {
		return ""
	}
	vV = vV.Elem()
	if vV.Kind() != reflect.Struct {
		return ""
	}
	vV = vV.FieldByName(name)
	return fmt.Sprintf("%s", vV.Interface())
}
