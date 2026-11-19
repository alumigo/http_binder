package decoder

import (
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/schema"
)

func Http[Data any](options ...schema.Traverser) []decoder.Decoder[Data] {

	return []decoder.Decoder[Data]{
		BodyFormData[Data](options...),
		BodyMultipart[Data](options...),
		BodyJson[Data](options...),
		Query[Data](options...),
		Header[Data](options...),
		Path[Data](options...),
	}
}

func HttpEmbeddedParam[Data any](embeddedParam any, options ...schema.Traverser) []decoder.Decoder[Data] {

	return []decoder.Decoder[Data]{
		BodyFormDataEmbeddedParam[Data](embeddedParam, options...),
		BodyMultipartEmbeddedParam[Data](embeddedParam, options...),
		BodyJsonEmbeddedParam[Data](embeddedParam, options...),
		QueryEmbeddedParam[Data](embeddedParam, options...),
		HeaderEmbeddedParam[Data](embeddedParam, options...),
		PathEmbeddedParam[Data](embeddedParam, options...),
	}
}
