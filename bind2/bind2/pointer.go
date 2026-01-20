package bind2

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type Pointer[T any] struct {
	*node.Pointer
	item BindT[T]

	validator.ValidatorsT[*T]
	conversion.ConversionsT[*T]
}

func NewPointer[T any](n node.Node, tags []string) (Bind, bool, error) {

	pointer, ok := n.(*node.Pointer)
	if !ok {
		return nil, false, nil
	}

	bind, ok1, err := Auto(pointer.Element(), tags)
	if !ok1 || err != nil {
		return nil, ok1, err
	}

	assert, ok := bind.(BindT[T])
	if !ok {
		return nil, false, nil
	}

	return &Pointer[T]{
		Pointer: pointer,
		item:    assert,
	}, true, nil

}

func (this *Pointer[T]) extractNonNil(target **T) *T {

	data := *target

	if data == nil {
		return new(T)
	}

	return data
}

func (this *Pointer[T]) AddConversionsNested(conversions []conversion.Conversion) {

	this.AddConversions(conversions)
	this.item.AddConversionsNested(conversions)
}

func (this *Pointer[T]) SetConversion(target **T, value container.Getter) (bool, error) {

	result, ok, err := this.ConvertT(value.Get())
	if err != nil {
		return false, err
	}
	if !ok {

		// fall back to iterator
		return this.SetElement(target, value)
	}

	//itemValidator := this.item.GetValidator()
	//if itemValidator != nil {
	//	err = validator.NewSliceItem(validator.ValidatorsT[Field](itemValidator)).ValidateT(result)
	//	if err != nil {
	//		return false, err
	//	}
	//}

	err = this.Validate(result)
	if err != nil {
		return false, err
	}
	//data := this.extractNonNil(target)

	*target = result

	return true, nil
}

func (this *Pointer[T]) SetElement(target **T, value container.Getter) (bool, error) {

	data := this.extractNonNil(target)

	ok, err := this.item.SetT(data, value)
	if !ok || err != nil {
		return ok, err
	}

	*target = data
	return true, nil
}

func (this *Pointer[T]) SetT(target **T, value container.Getter) (bool, error) {

	data := this.extractNonNil(target)

	ok, err := this.item.SetT(data, value)
	if !ok || err != nil {
		return ok, err
	}

	*target = data
	return true, nil
}

func (this *Pointer[T]) Set(rv any, value container.Getter) (bool, error) {

	return this.SetT(rv.(**T), value)
}

func (this *Pointer[T]) IsSettable(value any) (ok bool) {

	_, ok = value.(**T)
	return ok
}
