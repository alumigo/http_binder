package bind2

import (
	"github.com/fatih/structtag"
	"github.com/gookit/goutil/arrutil"
)

func OptTagKey(tags []string) Option {

	return func(bind Bind /*, field *lo.Entry[int, Field]*/) error {

		Str, ok := bind.(StructBind)
		if !ok {
			return nil
		}

		for i := range Str.FieldIndexes() {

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

			bind.(StructBind).AddKey(i, result)
		}

		return nil
	}
}
