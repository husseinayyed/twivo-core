package helper

import (
	"reflect"
	"testing"
)

type User struct {
	Name   string `redis:"name"`
	Age    int `redis:"age"`
	secret string `redis:"secret"`
	
}

// Verify lowercase field names, preserved values, and omission of unexported fields.
func TestStructToArgs(t *testing.T) {

	user := User{Name: "user", Age: 18, secret: "hidden"}
	got := StructToArgs(user)
	want := []string{"name", "user", "age", "18"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("StructToArgs() = %#v, want %#v", got, want)
	}
}
