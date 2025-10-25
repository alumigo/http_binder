package binder

//
//import (
//	"github.com/aeralia/conversion/conversion"
//	"github.com/aeralia/http_binder/source"
//)
//
//type Opt func(*OptReceiver)
//
//type OptReceiver struct {
//	Keys        []BinderSource
//	Conversions []conversion.Convertible
//}
//
//func Query(key ...string) Opt {
//
//	return func(receiver *OptReceiver) {
//		receiver.Keys = append(receiver.Keys, source.KeyValue{
//			Keys:   key,
//			Source: source.SourceQuery,
//		})
//	}
//}
//
//func Body(key ...string) Opt {
//
//	return func(receiver *OptReceiver) {
//		receiver.Keys = append(receiver.Keys, source.KeyValue{
//			Keys:   key,
//			Source: source.SourceBody,
//		})
//	}
//}
//
//func Header(key ...string) Opt {
//
//	return func(receiver *OptReceiver) {
//		receiver.Keys = append(receiver.Keys, source.KeyValue{
//			Keys:   key,
//			Source: source.SourceHeader,
//		})
//	}
//}
//
//func Path(key string) Opt {
//
//	return func(receiver *OptReceiver) {
//		receiver.Keys = append(receiver.Keys, source.KeyValue{
//			Keys:   []string{key},
//			Source: source.SourcePath,
//		})
//	}
//}
//
//func Method() Opt {
//
//	return func(receiver *OptReceiver) {
//		receiver.Keys = append(receiver.Keys, source.KeyValue{
//			//Method: true,
//			Source: source.SourceMethod,
//		})
//	}
//}
