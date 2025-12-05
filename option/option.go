package option

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_binder/source"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type BaseOption interface {
	Convertibles(convertibles ...conversion.Convertible)
	Source(convertibles ...source.Source)
}

type Option[Type any] interface {
	BaseOption

	Conversion(convertibles ...conversion.Conversion[Type])
	Validators(validator ...validator.Validator[Type])
}

type Processor[Type any] interface {
	Option[Type]
	ForType(source.Type) (Processor[Type], bool)
	GetValue(v container.Getter, suffix []any) (data container.Getter, ok bool, err error)
	Validate(validator Type) error
	Convert(value any) (result Type, ok bool, err error)
}
