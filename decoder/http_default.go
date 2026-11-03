package decoder

import (
	"github.com/alumigo/http_server/decoder"
)

func HttpDefault[Data any](maxMemory int64) decoder.Decoders[Data] {

	return decoder.Decoders[Data]{
		BodyFormData[Data](),
		BodyMultipart[Data](maxMemory),
		BodyJson[Data](),
		Query[Data](),
		Header[Data](),
		Path[Data](),
	}
}
