package embedded

import (
	"github.com/aeralia/http_binder/binder/addressable"
	"github.com/aeralia/value/node"
	"github.com/aeralia/value/node/embedded"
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

func OptionStructField(node node.Node) error {

	return embedded.OptionStructField(OptionFactory)(node)
}
