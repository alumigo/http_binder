package binder

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/samber/lo"
	"github.com/samber/lo/mutable"
	"github.com/stretchr/testify/assert"
	"sync"
	"testing"
)

type TestNewQueryFunStruct[Type any] struct {
	Query       [][]string
	Header      [][]string
	Body        [][]string
	Var         *Type
	Conversions []conversion.Convertible
}

func (v TestNewQueryFunStruct[Type]) Set(val any) {

	va, _ := val.(Type)
	*v.Var = va
}

type Data struct {
	Query int
}

func (t *Data) Binder() func(**Data) []BinderCall2 {

	query := NewBinder2[int]().Query("locale")

	return func(d **Data) []BinderCall2 {

		return []BinderCall2{
			query.Bind(&(*d).Query),
		}

	}
}

type TestNewQueryFunStructI interface {
	Set(val any)
}

func TestNewQuery(t *testing.T) {

	da := &Data{
		Query: 999999,
	}
	fn := da.Binder()

	results := make([]*Data, 100)
	calls := make([]func(*sync.WaitGroup), 100)
	expected := make([]int, 100)

	for i := range results {

		data := &Data{}
		expected[i] = i
		results[i] = data
		calls[i] = func(wg *sync.WaitGroup) {
			defer wg.Done()

			fn(&data)[0].Set(i)
		}
	}

	mutable.Shuffle(calls)
	wg := &sync.WaitGroup{}
	for _, call := range calls {
		wg.Add(1)
		go call(wg)
	}

	wg.Wait()

	res := lo.Map(results, func(item *Data, _ int) int {
		return item.Query
	})
	assert.Equal(t, expected, res)

}
