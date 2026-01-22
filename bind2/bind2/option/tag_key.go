package option

import (
	"github.com/aeralia/http_binder/bind2/bind2"
	"github.com/fatih/structtag"
	"github.com/gookit/goutil/arrutil"
	"github.com/samber/lo"
)

func TagKey(tags []string) bind2.Option {

	return func(bind bind2.Bind, field *lo.Entry[int, bind2.Field]) error {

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

		bind.(bind2.StructBind).SetKey(field.Key, result)

		return nil
	}
}
