package helpers

import (
	"context"
	"fmt"
	"time"

	"xn--gckvb8fzb.com/glides/runtime"
)

const backgroundTimeout = 30 * time.Second

func Background(rt *runtime.Runtime, name string, fn func(ctx context.Context) error) {
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				rt.Error(name, "background task panicked", "panic", fmt.Sprint(recovered))
			}
		}()

		ctx, cancel := context.WithTimeout(context.Background(), backgroundTimeout)
		defer cancel()
		if err := fn(ctx); err != nil {
			rt.Error(name, "background task failed", "error", err)
		}
	}()
}
