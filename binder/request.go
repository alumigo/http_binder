package binder

import (
	"github.com/aeralia/value/value"
	"net/http"
)

type Request struct {
	Request *http.Request
	Parsed  map[Source]value.KeyValueGetter
}
