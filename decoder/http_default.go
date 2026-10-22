package decoder

import (
	"github.com/alumigo/http_server/decoder"
)

func HttpDefault[Data any]() decoder.DecodersT[Data] {

	return decoder.DecodersT[Data]{
		BodyFormData[Data](),
		BodyMultipart[Data](),
		BodyJson[Data](),
		Query[Data](),
		Header[Data](),
		Path[Data](),
	}
}
