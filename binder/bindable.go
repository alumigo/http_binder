package binder

type Bindable[Container any] interface {
	Binder() []Binder[Container]
}
