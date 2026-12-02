package encoder

import (
	"net/http/httptest"
	"testing"

	"github.com/alumigo/content_type"
	"github.com/alumigo/http_server/encoder"
	"github.com/stretchr/testify/assert"
)

type JsonDefaultEmbeddedEmbeddedSub2 struct {
	Public string `body:"public"`
}

type JsonDefaultEmbeddedEmbeddedSub1 struct {
	Private string `body:"private"`
}
type JsonDefaultEmbeddedEmbedded struct {
	JsonDefaultEmbeddedEmbeddedSub2
	JsonDefaultEmbeddedEmbeddedSub1
	Production bool `body:"production"`
}

type JsonDefaultEmbeddedMapped struct {
	Embedded    JsonDefaultEmbeddedEmbedded  `body:"embedded"`
	EmbeddedPtr *JsonDefaultEmbeddedEmbedded `body:"embeddedPtr"`
	Data        map[string]string            `body:"data"`
}

func TestJsonDefaultEmbedded(t1 *testing.T) {

	t1.Run("value", func(t *testing.T) {

		payload := JsonDefaultEmbeddedMapped{
			Embedded: JsonDefaultEmbeddedEmbedded{
				Public:     "public",
				Private:    "private",
				Production: true,
			},
			EmbeddedPtr: &JsonDefaultEmbeddedEmbedded{
				Public:     "public",
				Private:    "private",
				Production: true,
			},
			Data: map[string]string{"a": "a"},
		}

		req := httptest.NewRequest("POST", "/", nil)
		req.Header.Set("Content-Type", "application/json")

		res := httptest.NewRecorder()

		binder := JsonDefault[JsonDefaultEmbeddedMapped]()
		err := binder.Encode(encoder.Parameter[JsonDefaultEmbeddedMapped]{
			Response:       payload,
			HttpRequest:    req,
			ResponseWriter: res,
			StatusCode:     200,
			ContentType:    content_type.Json,
		})

		assert.NoError(t, err)
	})

	t1.Run("pointer", func(t *testing.T) {

		payload := &JsonDefaultEmbeddedMapped{
			Embedded: JsonDefaultEmbeddedEmbedded{
				Public:     "public",
				Private:    "private",
				Production: true,
			},
			EmbeddedPtr: &JsonDefaultEmbeddedEmbedded{
				Public:     "public",
				Private:    "private",
				Production: true,
			},
			Data: map[string]string{"a": "a"},
		}

		req := httptest.NewRequest("POST", "/", nil)
		req.Header.Set("Content-Type", "application/json")

		res := httptest.NewRecorder()

		binder := JsonDefault[*JsonDefaultEmbeddedMapped]()
		err := binder.Encode(encoder.Parameter[*JsonDefaultEmbeddedMapped]{
			Response:       payload,
			HttpRequest:    req,
			ResponseWriter: res,
			StatusCode:     200,
			ContentType:    content_type.Json,
		})

		assert.NoError(t, err)
	})

}
