package extractor

import (
	"reflect"
)

type extractor[T any] struct {
	source any
}

func New[T any](source any) *extractor[T] {
	return &extractor[T]{
		source: source,
	}
}

func (t *extractor[T]) Extract() []T {
	switch reflect.TypeOf(t.source).Kind() {
	case reflect.Struct:
		return t.extractFromStruct()
	case reflect.Map:
		return t.extractFromMap()
	case reflect.Slice:
		return t.extractFromSlice()
	default:
		return nil
	}
}

func (t *extractor[T]) extractFromStruct() []T {
	var (
		list  []T
		value = reflect.ValueOf(t.source)
	)

	for i, f := range reflect.VisibleFields(value.Type()) {
		if !f.IsExported() {
			continue
		}
		if x, ok := value.Field(i).Interface().(T); ok {
			list = append(list, x)
		}
	}
	return list
}

func (t *extractor[T]) extractFromMap() []T {
	x, ok := t.source.(map[any]any)
	if !ok {
		return nil
	}

	var list []T
	for _, typ := range x {
		if x, ok := typ.(T); ok {
			list = append(list, x)
		}
	}
	return list
}

func (t *extractor[T]) extractFromSlice() []T {
	switch x := t.source.(type) {
	case []T:
		return x
	case []any:
		var list []T
		for _, typ := range x {
			if x, ok := typ.(T); ok {
				list = append(list, x)
			}
		}
		return list
	default:
		return nil
	}
}
