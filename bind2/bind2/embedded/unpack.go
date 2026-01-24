package embedded

func Unpack(a any) ([]Addressable, bool) {

	v, ok := a.(Embedded)
	if ok {
		return v.EmbeddedOption(), true
	}

	return nil, false
}
