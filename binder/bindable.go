package binder

type Bindable interface {
	Binder() []Binder
}
