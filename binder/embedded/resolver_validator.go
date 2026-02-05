package embedded

func ResolverValidator(a any) ([]Addressable, bool) {

	v, ok := a.(BinderValidator)
	if ok {
		return v.EmbeddedValidator(), true
	}

	return nil, false
}
