package binder

import (
	"encoding/json"
	"testing"

	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

func TestBenchmarkEqual(t *testing.T) {

	instanceBind := &BenchTest{}
	binder := (&BenchTest{}).Binder()
	src, _ := container.NewJson(testBenchBasic)

	instanceJson := &BenchTest{}
	_, _ = binder.Set(instanceBind, src)

	_ = json.Unmarshal(testBenchBasic, instanceJson)

	assert.Equal(t, instanceBind, instanceJson)
}
