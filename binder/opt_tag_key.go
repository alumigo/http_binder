package binder

import (
	"github.com/aeralia/reflection/node"
	"github.com/fatih/structtag"
	"github.com/gookit/goutil/arrutil"
)

func OptTagKey(tags []string) node.Option {

	return func(b node.Node) error {

		Str, ok := b.(node.StructNode)
		if !ok {
			return nil
		}

		for i := range Str.Fields(true) {

			field := Str.Field(i)

			parsed, err := structtag.Parse(string(field.Field().Tag))
			if err != nil {
				return err
			}

			result := arrutil.Map(parsed.Tags(), func(input *structtag.Tag) (target string, find bool) {

				ok = arrutil.In(input.Key, tags)
				if !ok {
					return
				}

				return input.Name, true
			})

			//bind.(StructBind).SetFieldKey(i, result)
			//for _, v := range result {
			field.SetNames(result)
			//}
		}

		return nil
	}
}
