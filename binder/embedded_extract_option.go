package binder

import (
	"github.com/alumigo/http_binder/binder/addressable"
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/embedded"
)

type EmbeddedOption interface {
	EmbeddedOption() []addressable.Option
}

func EmbeddedOptionExtractor(a any) ([]addressable.Option, bool) {

	v, ok := a.(EmbeddedOption)
	if ok {
		return v.EmbeddedOption(), true
	}

	return nil, false
}

func OptionEmbedded(node schema.Node) error {

	return embedded.OptionType(EmbeddedOptionExtractor)(node)
}

func OptionEmbeddedStructField(node schema.Node) error {

	return embedded.OptionStructField(EmbeddedOptionExtractor)(node)
}
