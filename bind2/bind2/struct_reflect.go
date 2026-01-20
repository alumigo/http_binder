package bind2

import (
	"errors"
	"reflect"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/validator/validator"
	"github.com/aeralia/value/container"
)

type StructReflect struct {
	node.StructNode

	//validator  []validator.Validator
	//conversion []conversion.Conversion

	validator.Validators
	conversion.Conversions

	fields []*FieldReflect
}

func NewStructReflect(
	n node.Node,
	tags []string,
) (Bind, bool, error) {

	structNode, ok := n.(node.StructNode)
	if !ok {
		return nil, false, nil
	}

	result := &StructReflect{
		StructNode: structNode,
		fields:     make([]*FieldReflect, 0, structNode.FieldLength()),
	}

	for _, f := range structNode.Fields() {

		field, ok2, err := NewFieldReflect(f, tags)
		if err != nil {
			return nil, false, err
		}
		if !ok2 {
			return nil, false, errors.New("unable to resolve field")
		}
		result.fields = append(result.fields, field)

	}

	return result, true, nil
}

func (this *StructReflect) AddConversionsNested(conversions []conversion.Conversion) {

	this.AddConversions(conversions)
	for _, field := range this.fields {
		field.AddConversionsNested(conversions)
	}
}

func (this *StructReflect) IsSettable(value any) bool {

	return PointerTo(this.Type(), value)

}

func (this *StructReflect) SetReflect(target reflect.Value, value container.Getter) (bool, error) {

	var oks bool

	for _, field := range this.fields {

		ok, err := field.SetReflect(target, value)

		if err != nil {
			return false, err
		}

		oks = oks || ok
	}

	return oks, nil
}

func (this *StructReflect) Set(target any, value container.Getter) (bool, error) {

	return this.SetReflect(reflect.ValueOf(target), value)

}
