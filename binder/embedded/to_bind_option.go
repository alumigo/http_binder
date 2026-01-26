package embedded

import (
	"github.com/aeralia/http_binder/binder"
)

func ToBindOption(resolver func(value any) ([]Addressable, bool)) binder.Option {

	return func(bind binder.Bind /*, field *lo.Entry[int, binder.Field]*/) error {

		rv, address, ok := AddressableResolver(bind, resolver)
		if !ok || len(address) == 0 {
			return nil
		}

		for _, addressable := range address {

			addr := addressable.Address()

			{
				addrBind, ok := bind.Address(rv)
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

			//if StructOk {
			//
			//	for i := range Str.FieldIndexes() {
			//
			//		field, ok := Str.Field(i).Address(reflect.ValueOf(rv))
			//		if !ok {
			//			continue
			//		}
			//
			//	}
			//}
			//
			//if field != nil {
			//	addrBind, ok := field.Value.Address(rv)
			//	if !ok {
			//		continue
			//	}
			//
			//	if addr == addrBind.Identifier() {
			//		err := field.Value.ApplyOption(addressable.Apply)
			//		if err != nil {
			//			return err
			//		}
			//	}
			//}

		}

		Str, StructOk := bind.(binder.StructBind)
		if StructOk {

			for i := range Str.FieldIndexes() {

				field := Str.Field(i)

				fieldAddress, filedOk := field.Address(rv)
				if !filedOk {
					continue
				}

				for _, addressable := range address {

					addr := addressable.Address()

					if addr == fieldAddress.Identifier() {
						err := field.ApplyOption(addressable.Apply)
						if err != nil {
							return err
						}
					}
				}
			}
		}

		return nil
	}
}
