package id

import (
	"reflect"
)

// IsInt64 returns true if the underlying type of T is int64.
func IsInt64[T Id](id T) bool {
	return reflect.TypeOf(id).Kind() == reflect.Int64
}
