package binder

func NewQueryBinder(keys ...string) StdBinderSource {

	return StdBinderSource{
		Keys: keys,
		//Method: false,
		Source: SourceQuery,
	}

}

//func NewBodyBinder(keys ...string) StdBinderSource {
//
//	return StdBinderSource{
//		Keys: keys,
//		//Method: false,
//		Source: SourceBody,
//	}
//
//}
