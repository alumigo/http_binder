package bind2

import (
	"reflect"

	"github.com/aeralia/reflection/node"
	"github.com/aeralia/value/container"
)

type Struct[T any] struct {
	*StructReflect
	//node.StructNode
	//
	//validator.ValidatorsT[T]
	//conversion.ConversionsT[T]
	//
	//fields []*FieldReflect
}

func NewStruct[T any](
	n node.Node,
	// tags []Option,
) (Bind, bool, error) {

	str, ok, err := NewStructReflect(n /*, tags*/)
	if !ok || err != nil {
		return nil, ok, err
	}

	if reflect.TypeFor[T]() != str.Type() {
		return nil, false, err
	}

	result := &Struct[T]{
		StructReflect: str.(*StructReflect),
		//StructNode:    structNode,
		//fields:        make([]*FieldReflect, 0, structNode.FieldLength()),
	}

	//for _, f := range structNode.Fields() {
	//
	//	nodeField, ok2, err := NewFieldReflect(f, tags)
	//	if err != nil {
	//		return nil, false, err
	//	}
	//	if !ok2 {
	//		return nil, false, errors.New("unable to resolve nodeField")
	//	}
	//	result.fields = append(result.fields, nodeField)
	//
	//}

	return result, true, nil
}

//func (this *Struct[T]) AddValidators(conversions []conversion.Conversion) {
//
//	conv := conversion.ConversionsT[T]{}
//	conv.AddConversions(this.StructReflect.Conversions)
//	conv.AddConversions(conversions)
//	this.StructReflect.Conversions = conv.Conversions()
//
//	for _, nodeField := range this.fields {
//		nodeField.AddConversionsNested(conversions)
//	}
//}
//func (this *Struct[T]) AddConversionsNested(conversions []conversion.Conversion) {
//
//	conv := conversion.ConversionsT[T]{}
//	conv.AddConversions(this.StructReflect.Conversions)
//	conv.AddConversions(conversions)
//	this.StructReflect.Conversions = conv.Conversions()
//
//	for _, nodeField := range this.fields {
//		nodeField.AddConversionsNested(conversions)
//	}
//}

//func (this *Struct[T]) IsSettable(value any) bool {
//
//	return PointerTo(this.Type(), value)
//
//}

func (this *Struct[T]) SetT(target *T, value container.Getter) (bool, error) {

	return this.SetReflect(reflect.ValueOf(target), value)

}
