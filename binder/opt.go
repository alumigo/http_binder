package binder

import (
	"github.com/aeralia/conversion/conversion"
)

type Opt func(*OptReceiver)

type OptReceiver struct {
	Keys        []BinderSource
	Conversions []conversion.Convertible
}

func Query(key ...string) Opt {

	return func(receiver *OptReceiver) {
		receiver.Keys = append(receiver.Keys, StdBinderSource{
			Keys:   key,
			Source: SourceQuery,
		})
	}
}

func Body(key ...string) Opt {

	return func(receiver *OptReceiver) {
		receiver.Keys = append(receiver.Keys, StdBinderSource{
			Keys:   key,
			Source: SourceBody,
		})
	}
}

func Header(key ...string) Opt {

	return func(receiver *OptReceiver) {
		receiver.Keys = append(receiver.Keys, StdBinderSource{
			Keys:   key,
			Source: SourceHeader,
		})
	}
}

func Path(key string) Opt {

	return func(receiver *OptReceiver) {
		receiver.Keys = append(receiver.Keys, StdBinderSource{
			Keys:   []string{key},
			Source: SourcePath,
		})
	}
}

func Method() Opt {

	return func(receiver *OptReceiver) {
		receiver.Keys = append(receiver.Keys, StdBinderSource{
			//Method: true,
			Source: SourceMethod,
		})
	}
}
