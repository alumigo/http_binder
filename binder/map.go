package binder

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
	//"github.com/aeralia/value/schema"
)

type Map[K comparable, V any] struct {
	*node.Map
	key  BindT[K]
	item BindT[V]

	ComposeBaseT[map[K]V]
	//validator.ValidatorsT[map[K]V]
	//conversion.ConversionsT[map[K]V]
	ComposeExecution
}

func (this *Map[K, V]) AddPreExecution(fn ...OptionExecutionEvent) {
	//TODO implement me
	panic("implement me")
}

func NewMap[K comparable, V any](n node.Node /*, options []Option*/) (Bind, bool, error) {

	asserted, ok := n.(*node.Map)
	if !ok {
		return nil, false, nil
	}

	m := &Map[K, V]{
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

func (this *Map[K, V]) Element() node.Node {

	return this.item
}

func (this *Map[K, V]) Key() node.Node {

	return this.key
}

func (this *Map[K, V]) Option(options ...node.Option) error {

	return node.Observers(options).Observe(this)
}

func (this *Map[K, V]) OptionRecursive(options ...node.Option) error {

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

func (this *Map[K, V]) SetConverted(target *map[K]V, v container.Get) (ok bool, err error) {

	var result map[K]V

	result, ok, err = this.conversions.ConvertT(v.Get())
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

func (this *Map[K, V]) SetIterator(target *map[K]V, source container.Get) (bool, error) {

	sourceKeyValue, ok1 := source.(container.MapGet)
	if !ok1 {
		return false, errors.NewTypeFromValue(sourceKeyValue, source, nil)
	}

	closureArg := struct {
		errs   errors.Map
		values map[K]V
	}{
		errs: errors.Map{},
	}

	closureArg.values = *target

	if closureArg.values == nil {
		closureArg.values = make(map[K]V)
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

	err := this.validators.Validate(closureArg.values)
	if err != nil {
		return false, err
	}

	if currentLength != len(closureArg.values) {

		*target = closureArg.values
		return true, nil
	}

	return false, nil
}

func (this *Map[K, V]) Set(target any, value container.Get) (bool, error) {

	return this.SetT(target.(*map[K]V), value)
}

func (this *Map[K, V]) SetT(target *map[K]V, value container.Get) (bool, error) {

	if len(this.conversions) > 0 {

		return this.SetConverted(target, value)
	}

	return this.SetIterator(target, value)
}

func (this *Map[K, V]) ConcreteNode() node.Node {

	return this
}

func (this *Map[K, V]) IsSettable(value any) bool {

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
