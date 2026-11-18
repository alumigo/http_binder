package decoder

import (
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/schema"
)

func HttpDefault[Data any](options ...schema.Traverser) decoder.Decoders[Data] {

	return decoder.Decoders[Data]{
		BodyFormData[Data](options...),
		BodyMultipart[Data](options...),
		BodyJson[Data](options...),
		Query[Data](options...),
		Header[Data](options...),
		Path[Data](options...),
	}
}
