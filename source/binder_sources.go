package source

//import (
//	"github.com/aeralia/value/container"
//	"github.com/samber/lo"
//)
//
//type Sources []Source
//
//func (receiver Sources) TypeFilter(T Type) ([]Source, bool) {
//
//	result := lo.FlatMap(receiver, func(item Source, index int) []Source {
//
//		res, ok := item.TypeFilter(T)
//		if ok {
//			return res
//		}
//
//		return nil
//	})
//
//	return Sources(result), len(result) > 0
//}

//func (receiver Sources) IsReceiving(Type option.Type) bool {
//
//	for _, binder := range receiver {
//		if binder.IsReceiving(Type) {
//			return true
//		}
//	}
//	return false
//}

//func (receiver Sources) Zero() (res T) {
//	return
//}
//
//func (receiver Sources) Get(v container.Getter, suffix ...any) (container.Getter, bool, error) {
//
//	for _, binder := range receiver {
//
//		val, ok, err := binder.Get(v, suffix...)
//		if ok || err != nil {
//			return val, ok, err
//		}
//		continue
//		//return val, nil
//
//	}
//
//	return nil, false, nil
//}
