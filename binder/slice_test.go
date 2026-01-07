package binder

import (
	"testing"

	"github.com/aeralia/value/container"
	"github.com/stretchr/testify/assert"
)

func TestSliceSet(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		setter Binder
		error  error
		source container.Getter
		target any
		isSet  bool
		expect any
	}{
		{
			name:   "basic",
			isSet:  true,
			target: &[]string{},
			setter: NewSlice[string](NewPrimitive[string]()),
			source: container.NewSlice([]string{"a", "b", "c"}, nil),
			expect: &[]string{"a", "b", "c"},
		},
		{
			name:   "pre populated shorter",
			isSet:  true,
			target: &[]string{"A", "B"},
			setter: NewSlice[string](NewPrimitive[string]()),
			source: container.NewSlice([]string{"a", "b", "c"}, nil),
			expect: &[]string{"a", "b", "c"},
		},
		{
			name:   "pre populated longer",
			isSet:  true,
			target: &[]string{"A", "B", "C", "D"},
			setter: NewSlice[string](NewPrimitive[string]()),
			source: container.NewSlice([]string{"a", "b", "c"}, nil),
			expect: &[]string{"a", "b", "c", "D"},
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			ok, err := testCase.setter.Set(testCase.target, testCase.source)

			if testCase.error != nil {

				assert.Equal(t, testCase.isSet, ok)
				assert.Equal(t, testCase.error, err)

			} else {

				assert.Equal(t, testCase.isSet, ok)
				assert.NoError(t, err)

				assert.Equal(t, testCase.target, testCase.expect)
			}

		})
	}
}
