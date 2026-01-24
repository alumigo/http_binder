package embedded

import (
	"github.com/aeralia/http_binder/bind2/bind2"
	"github.com/samber/lo"
)

func ToBindOption(resolver func(any any) ([]Addressable, bool)) bind2.Option {

	return func(bind bind2.Bind, field *lo.Entry[int, bind2.Field]) error {

		ptr, address, ok := AddressableResolver(bind, resolver)
		if !ok || len(address) == 0 {
			return nil
		}

		for _, addressable := range address {

			addr := addressable.Address()

			{
				addrBind, ok := bind.Address(ptr)
				if !ok {
					continue
				}

				if addr == addrBind.Identifier() {
					err := bind.ApplyOption(addressable.Apply)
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
					err := field.Value.ApplyOption(addressable.Apply)
					if err != nil {
						return err
					}
				}
			}

		}

		return nil
	}
}
