package encoder

import (
	errors2 "errors"
	"reflect"
	"time"
	"unsafe"

	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/encoder"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/reflection/node/helper"
	"github.com/elnormous/contenttype"
)

type Binder[T any] struct {
	binder binder.Bind
	node   node.Node
	isPtr  bool
	encoder.WrapEncoder[T]
	encoder   encoder.EncoderT[any]
	component component.Component
}

func NewEncoder[T any](
	component component.Component,
	tags map[string]string,
	Encoder encoder.EncoderT[any],
	options ...node.Option,
) (*Binder[T], error) {

	var t T
	b, ok, err := binder.AutoWithOptionRecursiveFromReflection(reflect.TypeOf(t), options...)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.NewArgument("cannot create binder for type T", nil)
	}

	skips := []reflect.Type{
		reflect.TypeOf(time.Time{}),
	}

	n := b.FieldModify(skips, helper.ReplaceTag(tags))
	ptr, ptrOk := n.(*node.Pointer)
	if ptrOk {

		n = ptr.Element()
		_, ptrPtrOk := n.(*node.Pointer)
		if ptrPtrOk {
			return nil, errors.NewArgument("encoder does not support pointer to pointer", nil)
		}
	}

	err = n.OptionRecursive(options...)
	if err != nil {
		return nil, err
	}

	//err = sonic.Pretouch(n.Type())
	//if err != nil {
	//	return nil, err
	//}

	//b.FieldModify()

	result := &Binder[T]{
		isPtr:     ptrOk,
		binder:    b,
		node:      n,
		encoder:   Encoder,
		component: component,
		//DecoderT: decoder,
	}
	result.WrapEncoder = encoder.WrapEncoder[T]{
		ComposeEncoderT: result,
	}
	return result, err
}

func (this *Binder[T]) Schema() node.Node {

	return this.binder
}

func (this *Binder[T]) ContentTypes() []contenttype.MediaType {

	return []contenttype.MediaType{
		{
			Type:    "application",
			Subtype: "json",
			//Parameters: parameter,
		},
	}
}

func (this *Binder[T]) Component() component.Component {

	return this.component

}

func (this *Binder[T]) EncodeT(p encoder.Parameter[T]) error {

	p.Writer.Header().Set("Content-Type", p.ContentType.String())

	if this.isPtr {

		us := unsafe.Pointer(reflect.ValueOf(p.Data).Pointer())

		converted := reflect.NewAt(this.node.Type(), us).Interface()

		param := encoder.ParameterWithData[T, any](p, converted)
		err := this.encoder.EncodeT(param)
		if err != nil {
			return err
		}
		return nil

	} else {
		// TODO FIX
		return errors2.New("only pointer types are supported")
	}

	//return nil

	//enc := sonic.ConfigDefault.NewEncoder(p.Writer)
	//return enc.Encode(data)

	//a := struct {
	//	Locale      string    "json:\"locale\" query:\"locale\""
	//	RequestDate time.Time "header:\"request-date\" json:\"request-date\""
	//	Name        string    "json:\"name\""
	//	Level       int       "json:\"level\""
	//	BirthDate   time.Time "json:\"birthDate\" default:\"2024-07-11T07:18:13+07:00\""
	//	Bio         struct {
	//		Name string "minLength:\"1\" json:\"name\" form:\"name\""
	//		Age  uint32 "json:\"age\" form:\"age\" minimum:\"17\" maximum:\"99\""
	//	} "json:\"bio\" description:\"bio\""
	//	Address []struct {
	//		Address string "required:\"true\" json:\"address\" form:\"address\""
	//		Number  string "required:\"true\" json:\"number\" form:\"number\""
	//	} "json:\"address\" minItems:\"1\" maxItems:\"2\" description:\"address\""
	//	Document *struct {
	//		Type       string    "json:\"type\" form:\"type\" constant:\"PASSPORT VISA CITIZENSHIP\" required:\"true\""
	//		Number     string    "minLength:\"5\" json:\"number\" form:\"number\" pattern:\"^[a-zA-Z0-9]+$\" maxLength:\"5\""
	//		DateIssued time.Time "json:\"x-now\" form:\"x-now\""
	//	} "description:\"document\" json:\"document\""
	//	FileHeader *struct {
	//		Filename  string
	//		Header    map[string][]string
	//		Size      int64
	//		content   []uint8
	//		tmpfile   string
	//		tmpoff    int64
	//		tmpshared bool
	//	} "json:\"fileHeader\" description:\"fileHeader\""
	//	File   multipart.File "json:\"file\" description:\"file\""
	//	Office []string       "json:\"office\""
	//}{Locale: "", RequestDate: time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC), Name: "", Level: 0, BirthDate: time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC), Bio: struct {
	//	Name string "minLength:\"1\" json:\"name\" form:\"name\""
	//	Age  uint32 "json:\"age\" form:\"age\" minimum:\"17\" maximum:\"99\""
	//}{Name: "", Age: 0x0}, Address: []struct {
	//	Address string "required:\"true\" json:\"address\" form:\"address\""
	//	Number  string "required:\"true\" json:\"number\" form:\"number\""
	//}(nil), Document: (*struct {
	//	Type       string    "json:\"type\" form:\"type\" constant:\"PASSPORT VISA CITIZENSHIP\" required:\"true\""
	//	Number     string    "minLength:\"5\" json:\"number\" form:\"number\" pattern:\"^[a-zA-Z0-9]+$\" maxLength:\"5\""
	//	DateIssued time.Time "json:\"x-now\" form:\"x-now\""
	//})(nil), FileHeader: (*struct {
	//	Filename  string
	//	Header    map[string][]string
	//	Size      int64
	//	content   []uint8
	//	tmpfile   string
	//	tmpoff    int64
	//	tmpshared bool
	//})(nil), File: multipart.File(nil), Office: []string(nil)}
	//_ = a
}
