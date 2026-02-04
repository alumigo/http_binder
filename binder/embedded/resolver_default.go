package embedded

func ResolverDefault(a any) ([]Addressable, bool) {

	v, ok := a.(Embedded)
	if ok {
		return v.EmbeddedOption(), true
	}

	return nil, false
}
