package extractor_test

import (
	"testing"

	"github.com/mcrgnt/extractor"
	"github.com/stretchr/testify/assert"
)

func Test_ExtractFromStructFields(t *testing.T) {
	var testCases = []struct {
		name   string
		given  any
		expect any
	}{
		{
			name: "struct with no string fields",
			given: struct {
				A int64
				B int64
			}{},
			expect: []string(nil),
		},
		{
			name: "struct with one no exported string field",
			given: struct {
				a string
				B int64
			}{
				a: "some",
			},
			expect: []string(nil),
		},
		{
			name: "struct with one exported string field",
			given: struct {
				A string
				B int64
			}{
				A: "some",
			},
			expect: []string{"some"},
		},
		{
			name: "struct with two exported string fields",
			given: struct {
				A string
				B string
			}{
				A: "some one",
				B: "some two",
			},
			expect: []string{"some one", "some two"},
		},
	}

	for _, tc := range testCases {
		var actual = extractor.New[string](tc.given).Extract()
		assert.Equal(t, tc.expect, actual)
	}
}

func Test_ExtractFromMap(t *testing.T) {
	var testCases = []struct {
		name   string
		given  any
		expect any
	}{
		{
			name:   "wrong map type",
			given:  map[any]string{"key": "some"},
			expect: []string(nil),
		},
		{
			name:   "empty",
			given:  map[any]any{},
			expect: []string(nil),
		},
		{
			name:   "one string value",
			given:  map[any]any{"key1": "some", "key2": 56},
			expect: []string{"some"},
		},
		{
			name:   "one string value",
			given:  map[any]any{"key1": "some one", "key2": 56, "key3": "some two"},
			expect: []string{"some one", "some two"},
		},
	}

	for _, tc := range testCases {
		var actual = extractor.New[string](tc.given).Extract()
		assert.Equal(t, tc.expect, actual)
	}
}

func Test_ExtractFromSlice(t *testing.T) {
	var testCases = []struct {
		name   string
		given  any
		expect any
	}{
		{
			name:   "wrong slice type",
			given:  []int64{1},
			expect: []string(nil),
		},
		{
			name:   "slice of any: empty",
			given:  []any{},
			expect: []string(nil),
		},
		{
			name:   "slice of any: one needable",
			given:  []any{6, "some"},
			expect: []string{"some"},
		},
		{
			name:   "slice of any: two needable",
			given:  []any{6, "some one", nil, nil, "some two", func() {}},
			expect: []string{"some one", "some two"},
		},
		{
			name:   "slice of type: empty",
			given:  []string{},
			expect: []string{},
		},
		{
			name:   "slice of type: one element",
			given:  []string{"some"},
			expect: []string{"some"},
		},
		{
			name:   "slice of type: two elements",
			given:  []string{"some one", "some two"},
			expect: []string{"some one", "some two"},
		},
	}

	for _, tc := range testCases {
		var actual = extractor.New[string](tc.given).Extract()
		assert.Equal(t, tc.expect, actual)
	}
}
