package id

import (
	"reflect"
)

// IsString returns true if the underlying type of T is string.
func IsString[T Id](id T) bool {
	return reflect.TypeOf(id).Kind() == reflect.String
}
