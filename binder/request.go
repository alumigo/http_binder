package binder

import (
	"net/http"

	"github.com/aeralia/http_binder/source"
	"github.com/aeralia/value/container"
)

type Request struct {
	Request *http.Request
	Parsed  map[source.Source]container.KeyValueGetter
}
