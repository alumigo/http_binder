package binder

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	//"github.com/aeralia/value/schema"
)

type Map[M ~map[K]V, K comparable, V any] struct {
	*node.Map
	key  BindT[K]
	item BindT[V]

	//ComposeBaseT[map[K]V]

	validatorsT[map[K]V]
	conversionsT[map[K]V]

	ComposeExecution
}

func NewMap[M ~map[K]V, K comparable, V any](n node.Node) (Bind, bool, error) {

	asserted, ok := n.(*node.Map)
	if !ok {
		return nil, false, nil
	}

	m := &Map[M, K, V]{
		Map: asserted,
	}

	var err error
	var bind Bind

	{
		bind, ok, err = Auto(asserted.Key())
		if !ok || err != nil {
			return nil, ok, err
		}
		m.key, ok = bind.(BindT[K])
		if !ok {
			return nil, false, nil
		}
	}

	{
		bind, ok, err = Auto(asserted.Element())
		if !ok || err != nil {
			return nil, ok, err
		}
		m.item, ok = bind.(BindT[V])
		if !ok {
			return nil, false, nil
		}
	}

	return m, true, nil

}

func (this *Map[M, K, V]) AddPreExecution(fn ...OptionExecutionEvent) {
	//TODO implement me
	panic("implement me")
}

func (this *Map[M, K, V]) Element() node.Node {

	return this.item
}

func (this *Map[M, K, V]) Key() node.Node {

	return this.key
}

func (this *Map[M, K, V]) Option(options ...node.Option) error {

	return node.Observers(options).Observe(this)
}

func (this *Map[M, K, V]) OptionRecursive(options ...node.Option) error {

	err := this.Option(options...)
	if err != nil {
		return err
	}

	err = this.key.OptionRecursive(options...)
	if err != nil {
		return err
	}

	return this.item.OptionRecursive(options...)
}

func (this *Map[M, K, V]) SetConverted(target *M, v container.Get) (ok bool, err error) {

	var result M

	result, ok, err = this.ConvertT(v.Get())
	if err != nil {
		return false, err
	}
	if ok {

		//if this.convertedValidator != nil {
		//
		//	err = this.convertedValidator.ValidateT(result)
		//	if err != nil {
		//		return false, err
		//	}
		//}

		*target = result

		return true, nil
	}

	// fall back to iterator
	return this.SetIterator(target, v)
}

func (this *Map[M, K, V]) SetIterator(target *M, source container.Get) (bool, error) {

	sourceKeyValue, ok1 := source.(container.MapGet)
	if !ok1 {
		return false, errors.NewTypeFromValue(sourceKeyValue, source, nil)
	}

	closureArg := struct {
		errs   errors.Map
		values M
	}{
		errs: errors.Map{},
	}

	closureArg.values = *target

	if closureArg.values == nil {
		closureArg.values = make(M)
	}

	currentLength := len(closureArg.values)

	sourceKeyValue.Iterate(func(k any, v any) bool {

		var key K

		ok, err := this.key.Set(&key, container.NewValue(k))
		if err != nil {
			//closureArg.errs = append(closureArg.errs, errors.NewWithKey(key, err))
			closureArg.errs[key] = err
			return true
		}
		if !ok {
			return true
		}

		val, _ := closureArg.values[key]

		var value container.Get
		value, ok = v.(container.Get)
		if !ok {
			closureArg.errs[k] = errors.NewTypeFromValue(value, v, nil)
			return true
		}

		ok, err = this.item.Set(&val, value)
		if err != nil {
			//closureArg.errs = append(closureArg.errs, errors.NewWithKey(key, err))
			closureArg.errs[key] = err
			return true
		}
		if !ok {
			return true
		}

		//closureArg.settable = true
		closureArg.values[key] = val
		return true
	})

	if len(closureArg.errs) > 0 {
		//return false, errors.NewErrors(closureArg.errs)
		return false, closureArg.errs
	}

	err := this.Validate(closureArg.values)
	if err != nil {
		return false, err
	}

	if currentLength != len(closureArg.values) {

		*target = closureArg.values
		return true, nil
	}

	return false, nil
}

func (this *Map[M, K, V]) Set(target any, value container.Get) (bool, error) {

	return this.SetT(target.(*M), value)
}

func (this *Map[M, K, V]) SetT(target *M, value container.Get) (bool, error) {

	if len(this.conversionsT) > 0 {

		return this.SetConverted(target, value)
	}

	return this.SetIterator(target, value)
}

func (this *Map[M, K, V]) ConcreteNode() node.Node {

	return this
}

func (this *Map[M, K, V]) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)
}

//func (this *Map[K, V]) Schema() schema.Schema {
//	//
//	//s := this.Map.Schema()
//	//s.Metadata = append(s.Metadata, this.SchemaMetadata()...)
//	//
//	//element := this.item.Schema()
//	//s.Element = &element
//	//
//	//key := this.key.Schema()
//	//s.Key = &key
//	//
//	//return s
//
//	return schema.Schema{}
//}
