// Package helper provides utilities for working with values and data structures.
package helper

import (
	"fmt"
	"reflect"
)

/*
StructToArgs converts a struct or non-nil pointer to a struct into alternating
lowercase field-name and field-value arguments. Only exported fields are
included, in declaration order, and values are converted to strings.

Parameters:
  - s: A struct or a non-nil pointer to a struct.

Returns:
  - []string: A flat slice containing each lowercase field name followed by its
    string-formatted value. The slice is empty if the struct has no exported fields.

A non-struct value or nil pointer is unsupported and will panic.
*/
func StructToArgs(s any) []string {
	v := reflect.ValueOf(s)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}

	t := v.Type()
	args := make([]string, 0, t.NumField()*2)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		redisTag := field.Tag.Get("redis")
		if !field.IsExported() {
			continue
		}
		// Keep each field name adjacent to its corresponding value.
		args = append(args, redisTag, fmt.Sprint(v.Field(i).Interface()))
	}
	return args
}
