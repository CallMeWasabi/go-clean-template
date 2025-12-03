package utils

import "reflect"

func ToPtrSafe[T any](t T) *T {
	v := reflect.ValueOf(t)

	if v.IsValid() &&
		(v.Kind() == reflect.Ptr || v.Kind() == reflect.Interface || v.Kind() == reflect.Slice || v.Kind() == reflect.Map) &&
		v.IsNil() {
		return nil
	}

	return &t
}
