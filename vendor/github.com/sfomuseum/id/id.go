package id

import (
	"fmt"
	"reflect"
	"strconv"
)

// Id is the constraint satisfied by supported identifier types: any type whose
// underlying type is string or int64.
type Id interface{ ~string | ~int64 }

// NewId returns t unchanged. It is a convenience for converting a value to a
// specific Id type.
func NewId[T Id](t T) T {
	return t
}

// FromString parses s as an ID of type T and is the inverse of AsString. For
// string types s is used as is; for int64 types it is parsed as a base 10
// integer and any parse error is returned.
func FromString[T Id](s string) (T, error) {
	var v T

	rv := reflect.ValueOf(&v).Elem()

	switch rv.Kind() {
	case reflect.String:
		rv.SetString(s)
	case reflect.Int64:
		i, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return v, err
		}
		rv.SetInt(i)
	default:
		return v, fmt.Errorf("unsupported ID type %T", v)
	}

	return v, nil
}

// AsString returns the string representation of id: the value itself for string
// IDs and its base 10 form for int64 IDs. Named types whose underlying type is
// string or int64 are handled in the same way.
func AsString[T Id](id T) string {

	switch v := any(id).(type) {
	case string:
		return v
	case int64:
		return strconv.FormatInt(v, 10)
	}

	rv := reflect.ValueOf(id)

	switch rv.Kind() {
	case reflect.String:
		return rv.String()
	case reflect.Int64:
		return strconv.FormatInt(rv.Int(), 10)
	default:
		return ""
	}
}
