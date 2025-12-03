package binder

import (
	"github.com/aeralia/http_binder/source"
	"github.com/aeralia/number/number"
	"github.com/aeralia/value/container"
)

type Primitive[Field number.Number | bool | string | rune, Container any] struct {
	bind func(*Container) *Field
	*Base[Field, Container]
	//opt func() (source.Source, option.Option[Field])
}

func NewPrimitive[Field number.Number | bool | string | rune, Container any](
	bind func(*Container) *Field,
	src ...source.Source,
) *Primitive[Field, Container] {

	result := &Primitive[Field, Container]{
		bind: bind,
	}

	result.Base = NewBase[Field, Container](result, src)
	return result
}

func (b *Primitive[Field, Container]) ForType(src source.Type) Binder[Container] {

	base := b.Base.ForType(src)
	if base == nil {
		return nil
	}

	clone := *b
	clone.Base = base
	return &clone

}

func (b *Primitive[Field, Container]) SetField(field *Field, v container.Getter, defaults bool, suffix ...any) (ok bool, err error) {

	var result Field
	var data container.Getter
	data, ok, err = b.Base.sources.GetValue(v, suffix...)
	if err != nil {
		return
	}

	if ok {

		result, err = b.Convert(data.Get())
		ok = err == nil
		if !ok {
			return
		}

	} else {

		if !defaults {
			return
		}

		result, ok = b.Default()
		if !ok {
			return
		}
	}

	err = b.Validate(result)
	*field = result
	return err == nil, err
}

//func (b *Primitive[Field, Container]) Get(v container.Getter, defaults bool, suffix ...any) (result Field, ok bool, err error) {
//
//	var data container.Getter
//	data, ok, err = b.Base.sources.GetValue(v, suffix...)
//	if err != nil {
//		return
//	}
//	if !ok {
//		if defaults {
//			result, ok = b.Default()
//		}
//		return
//	}
//
//	result, err = b.Convert(data.Get())
//	if err != nil {
//		return
//	}
//
//	err = b.Validate(result)
//	if err != nil {
//		return
//	}
//
//	return
//}

func (b *Primitive[Field, Container]) Set(c *Container, v container.Getter, suffix ...any) (ok bool, err error) {

	return b.SetField(b.bind(c), v, true, suffix...)

}
