package embedded

import (
	"github.com/alumigo/http_binder/binder/addressable"
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/embedded"
)

type EmbeddedOption interface {
	EmbeddedOption() []addressable.Option
}

func OptionFactory(a any) ([]addressable.Option, bool) {

	v, ok := a.(EmbeddedOption)
	if ok {
		return v.EmbeddedOption(), true
	}

	return nil, false
}

func OptionStructField(node schema.Node) error {

	return embedded.OptionStructField(OptionFactory)(node)
}
