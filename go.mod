module github.com/aeralia/http_binder

go 1.24.0

toolchain go1.24.9

replace (
	github.com/aeralia/chi v1.0.0 => ../chi
	github.com/aeralia/content_type v1.0.0 => ../content_type
	github.com/aeralia/conversion v1.0.0 => ../conversion
	github.com/aeralia/errors v1.0.0 => ../errors
	github.com/aeralia/factory v1.0.0 => ../factory
	github.com/aeralia/function v1.0.0 => ../function
	github.com/aeralia/http_server v1.0.0 => ../http_server
	github.com/aeralia/i18n v1.0.0 => ../i18n
	github.com/aeralia/number v1.0.0 => ../number
	github.com/aeralia/openapi v1.0.0 => ../openapi
	github.com/aeralia/reflection v1.0.0 => ../reflection
	github.com/aeralia/validator v1.0.0 => ../validator
	github.com/aeralia/value v1.0.0 => ../value
	github.com/aeralia/wrapper v1.0.0 => ../wrapper
)

require (
	github.com/aeralia/chi v1.0.0
	github.com/aeralia/conversion v1.0.0
	github.com/aeralia/errors v1.0.0
	github.com/aeralia/function v1.0.0
	github.com/aeralia/http_server v1.0.0
	github.com/aeralia/number v1.0.0
	github.com/aeralia/reflection v1.0.0
	github.com/aeralia/validator v1.0.0
	github.com/aeralia/value v1.0.0
	github.com/elnormous/contenttype v1.0.4
	github.com/fatih/structtag v1.2.0
	github.com/gookit/goutil v0.7.3
	github.com/samber/lo v1.52.0
	github.com/stretchr/testify v1.11.1

)

require (
	github.com/aeralia/content_type v1.0.0 // indirect
	github.com/aeralia/factory v1.0.0 // indirect
	github.com/aeralia/wrapper v1.0.0 // indirect
	github.com/bytedance/gopkg v0.1.3 // indirect
	github.com/bytedance/sonic v1.15.0 // indirect
	github.com/bytedance/sonic/loader v0.5.0 // indirect
	github.com/cloudwego/base64x v0.1.6 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/go-chi/chi/v5 v5.2.1 // indirect
	github.com/goccy/go-json v0.10.5 // indirect
	github.com/klauspost/cpuid/v2 v2.3.0 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	github.com/tidwall/gjson v1.18.0 // indirect
	github.com/tidwall/match v1.2.0 // indirect
	github.com/tidwall/pretty v1.2.1 // indirect
	github.com/twitchyliquid64/golang-asm v0.15.1 // indirect
	golang.org/x/arch v0.24.0 // indirect
	golang.org/x/sys v0.41.0 // indirect
	golang.org/x/text v0.34.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
