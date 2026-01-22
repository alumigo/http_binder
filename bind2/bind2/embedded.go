package bind2

import (
	"reflect"

	"github.com/samber/lo"
)

type EmbeddedValidator interface {
	Validator() []Addressable
}

type Addressable interface {
	Address() string
	Apply(Bind, *lo.Entry[int, Field]) error
}

func Embedded[T any](resolver func(T) []Addressable) Option {

	return func(bind Bind, field *lo.Entry[int, Field]) error {

		ptr, addressables := EmbeddedResolve(bind, resolver)
		if len(addressables) == 0 {
			return nil
		}

		for _, addressable := range addressables {

			addr := addressable.Address()

			{
				addrBind, ok := bind.Address(reflect.ValueOf(ptr))
				if !ok {
					continue
				}

				if addr == addrBind.Identifier() {
					err := bind.ApplyOption([]Option{addressable.Apply})
					if err != nil {
						return err
					}
				}
			}

			if field != nil {
				addrBind, ok := field.Value.Address(reflect.ValueOf(ptr))
				if !ok {
					continue
				}

				if addr == addrBind.Identifier() {
					err := field.Value.ApplyOption([]Option{addressable.Apply})
					if err != nil {
						return err
					}
				}
			}

		}

		return nil
	}
}

func EmbeddedResolve[T any](
	bind Bind,
	resolver func(T) []Addressable,
) (any, []Addressable) {

	{
		value := bind.New()
		if value.IsValid() {
			match, ok := value.Interface().(*T)
			if ok {
				return match, resolver(*match)
			}
		}
	}

	{
		value := bind.Create()
		match, ok := value.(T)
		if ok {
			ptr := &match
			return ptr, resolver(match)
		}
	}

	return nil, nil

}
