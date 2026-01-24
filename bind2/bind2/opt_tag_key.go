package bind2

import (
	"github.com/fatih/structtag"
	"github.com/gookit/goutil/arrutil"
	"github.com/samber/lo"
)

func OptTagKey(tags []string) Option {

	return func(bind Bind, field *lo.Entry[int, Field]) error {

		if field == nil {
			return nil
		}
		parsed, err := structtag.Parse(string(field.Value.Field().Tag))
		if err != nil {
			return err
		}

		result := arrutil.Map(parsed.Tags(), func(input *structtag.Tag) (target string, find bool) {

			ok := arrutil.In(input.Key, tags)
			if !ok {
				return
			}

			return input.Name, true
		})

		bind.(StructBind).AddKey(field.Key, result)

		return nil
	}
}
