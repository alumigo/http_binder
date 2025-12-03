package option

import "github.com/samber/lo"

type Options[T any] []Option[T]

func (this Options[T]) Flatten() []Option[T] {

	return lo.FlatMap(this, func(item Option[T], index int) []Option[T] {
		return item.Flatten()
	})
}
