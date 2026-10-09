module github.com/alumigo/http_binder

go 1.27

replace (
	github.com/alumigo/chi => ../chi
	github.com/alumigo/container => ../container
	github.com/alumigo/content_type => ../content_type
	github.com/alumigo/conversion => ../conversion
	github.com/alumigo/errors => ../errors
	github.com/alumigo/factory => ../factory
	github.com/alumigo/function => ../function
	github.com/alumigo/http_server => ../http_server
	github.com/alumigo/i18n => ../i18n
	github.com/alumigo/number => ../number
	github.com/alumigo/openapi => ../openapi
	github.com/alumigo/reflection => ../reflection
	github.com/alumigo/schema => ../schema
	github.com/alumigo/sonic => ../sonic
	github.com/alumigo/types => ../types
	github.com/alumigo/validator => ../validator
	github.com/alumigo/value => ../value
	github.com/alumigo/wrapper => ../wrapper
)

require (
	github.com/alumigo/container v0.0.0-00010101000000-000000000000
	github.com/alumigo/conversion v1.0.0
	github.com/alumigo/errors v0.0.0-00010101000000-000000000000
	github.com/alumigo/function v1.0.0
	github.com/alumigo/http_server v1.0.0-00010101000000-000000000000
	github.com/alumigo/schema v0.0.0-00010101000000-000000000000
	github.com/alumigo/sonic v0.0.0-00010101000000-000000000000
	github.com/alumigo/types v0.0.0-00010101000000-000000000000
	github.com/alumigo/validator v1.0.0-00010101000000-000000000000
	github.com/elnormous/contenttype v1.0.4
	github.com/fatih/structtag v1.2.0
	github.com/gookit/goutil v0.8.1
	github.com/samber/lo v1.53.0
	github.com/stretchr/testify v1.12.1
)

require (
	github.com/alumigo/content_type v1.0.0 // indirect
	github.com/alumigo/number v1.0.0 // indirect
	github.com/alumigo/value v1.0.0 // indirect
	github.com/bytedance/gopkg v0.1.4 // indirect
	github.com/bytedance/sonic v1.15.4 // indirect
	github.com/bytedance/sonic/loader v0.5.2 // indirect
	github.com/cloudwego/base64x v0.1.7 // indirect
	github.com/goccy/go-json v0.11.2 // indirect
	github.com/klauspost/cpuid/v2 v2.4.0 // indirect
	github.com/twitchyliquid64/golang-asm v0.15.1 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/arch v0.31.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
	golang.org/x/text v0.42.0 // indirect
)
