module github.com/aeralia/http_binder

go 1.24

replace (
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
	github.com/aeralia/conversion v1.0.0
	github.com/aeralia/errors v1.0.0
	github.com/aeralia/http_server v1.0.0
	github.com/aeralia/number v1.0.0
	github.com/aeralia/value v1.0.0
	github.com/gookit/goutil v0.7.1
	github.com/samber/lo v1.51.0
	github.com/stretchr/testify v1.10.0

)

require (
	github.com/aeralia/content_type v1.0.0 // indirect
	github.com/aeralia/function v1.0.0 // indirect
	github.com/aeralia/i18n v1.0.0 // indirect
	github.com/aeralia/reflection v1.0.0 // indirect
	github.com/aeralia/validator v1.0.0 // indirect
	github.com/aeralia/wrapper v1.0.0 // indirect
	github.com/bytedance/sonic v1.14.0 // indirect
	github.com/bytedance/sonic/loader v0.3.0 // indirect
	github.com/cloudwego/base64x v0.1.5 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/elnormous/contenttype v1.0.4 // indirect
	github.com/fatih/structtag v1.2.0 // indirect
	github.com/klauspost/cpuid/v2 v2.0.9 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	github.com/tidwall/gjson v1.18.0 // indirect
	github.com/tidwall/match v1.1.1 // indirect
	github.com/tidwall/pretty v1.2.1 // indirect
	github.com/twitchyliquid64/golang-asm v0.15.1 // indirect
	golang.org/x/arch v0.0.0-20210923205945-b76863e36670 // indirect
	golang.org/x/text v0.28.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
