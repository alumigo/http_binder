package binder

type Bindable[Type any] interface {
	Binder() []Binder[Type]
}
