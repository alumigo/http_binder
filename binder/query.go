package binder

import "github.com/aeralia/http_binder/source"

func NewQueryBinder(keys ...any) *source.KeyValue {

	return source.NewKeyValue(
		source.SourceQuery,
		keys,
	)

}

//func NewBodyBinder(keys ...string) KeyValue {
//
//	return KeyValue{
//		Keys: keys,
//		//Method: false,
//		Source: SourceBody,
//	}
//
//}
