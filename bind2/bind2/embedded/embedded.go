package embedded

import (
	"reflect"

	"github.com/aeralia/http_binder/bind2/bind2"
	"github.com/samber/lo"
)

type EmbeddedValidator interface {
	Validator() []Addressable
}

type Addressable interface {
	Address() string
	Apply(bind2.Bind, *lo.Entry[int, bind2.Field]) error
}

type ValidatorI interface {
	Validator() []Addressable
}

func ValidatorUnpack(a any) ([]Addressable, bool) {

	v, ok := a.(ValidatorI)
	if ok {
		return v.Validator(), true
	}

	return nil, false

}

func Embedded(resolver func(any2 any) ([]Addressable, bool)) bind2.Option {

	return func(bind bind2.Bind, field *lo.Entry[int, bind2.Field]) error {

		ptr, addressables, ok := EmbeddedResolve(bind, resolver)
		if !ok || len(addressables) == 0 {
			return nil
		}

		for _, addressable := range addressables {

			addr := addressable.Address()

			{
				addrBind, ok := bind.Address(ptr)
				if !ok {
					continue
				}

				if addr == addrBind.Identifier() {
					err := bind.ApplyOption([]bind2.Option{addressable.Apply})
					if err != nil {
						return err
					}
				}
			}

			if field != nil {
				addrBind, ok := field.Value.Address(ptr)
				if !ok {
					continue
				}

				if addr == addrBind.Identifier() {
					err := field.Value.ApplyOption([]bind2.Option{addressable.Apply})
					if err != nil {
						return err
					}
				}
			}

		}

		return nil
	}
}

func EmbeddedResolve(
	bind bind2.Bind,
	resolver func(any) ([]Addressable, bool),
) (_ reflect.Value, _ []Addressable, _ bool) {

	value := bind.New()
	if !value.IsValid() {
		return
	}

	result, ok := resolver(value.Interface())
	if ok {
		return value.Elem(), result, ok
	}

	if value.IsNil() {
		return
	}

	result, ok = resolver(value.Elem())
	if !ok {
		return
	}

	return value, result, ok
}
