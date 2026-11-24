package request

import (
	"github.com/alumigo/binder/addressable"
	"github.com/alumigo/conversion"
	"golang.org/x/text/language"
)

type HeaderLanguage struct {
	AcceptLanguage []language.Tag `header:"accept-language"`
}

func NewHeaderLanguage() HeaderLanguage {
	return HeaderLanguage{}
}

func (this *HeaderLanguage) EmbeddedConversion(any) ([]addressable.Conversion, error) {

	return []addressable.Conversion{
		addressable.NewConversion(&this.AcceptLanguage,
			conversion.NewListAt[[]language.Tag](0,
				conversion.NewWrapAnySource[string, []language.Tag](conversion.NewLanguageFromAcceptLanguage()),
			),
		),
	}, nil
}
