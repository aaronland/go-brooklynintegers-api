package api

import (
	"fmt"

	"github.com/tidwall/gjson"		
)

type Response struct {
	raw []byte
}

func (rsp *Response) Int() (int64, error) {

	ints := gjson.GetBytes(rsp.raw, "integers.0.integer")

	if !ints.Exists() {
		return -1, fmt.Errorf("Failed to generate any integers")
	}

	i := ints.Int()
	return i, nil
}

func (rsp *Response) Stat() string {

	r := gjson.GetBytes(rsp.raw, "stat")

	if !r.Exists() {
		return ""
	}

	return r.String()
}

func (rsp *Response) Ok() (bool, error) {

	stat := rsp.Stat()

	if stat == "ok" {
		return true, nil
	}

	return false, rsp.Error()
}

func (rsp *Response) Error() error {

	c := gjson.GetBytes(rsp.raw, "error.code")
	m := gjson.GetBytes(rsp.raw, "error.message")

	if !c.Exists() {
		return fmt.Errorf("Failed to parse error code")
	}

	if !m.Exists() {
		return fmt.Errorf("Failed to parse error message")
	}

	err := Error{
		Code:    c.Int(),
		Message: m.String(),
	}

	return &err
}

