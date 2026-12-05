package main

import (
	"context"
	"time"
	"github.com/husseinayyed/twivo-core/pkg/bootstrap"
	"github.com/husseinayyed/twivo-core/pkg/twivo"
)

func main() {
	bootstrap.MustRun()
	ctx := context.Background()
	err := twivo.SetCache(ctx, "test", "value", 60*time.Second)
	if err != nil {
		panic(err)
	}
	val, err := twivo.GetCache(ctx, "test",4*time.Second)
	if err != nil {
		panic(err)
	}
	if val == nil {
		panic("value is nil")
	}
	if val != nil {
	println(val.(string))
	}
	for {

	}
}
