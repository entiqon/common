package testkit_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	ekit "github.com/entiqon/common/testkit"
)

func TestAsync(t *testing.T) {
	t.Run("Context", func(t *testing.T) {
		ctx := ekit.Context(t, time.Millisecond)
		<-ctx.Done()
		ekit.ErrorIs(t, ctx.Err(), context.DeadlineExceeded)

		t.Run("Edge", func(t *testing.T) {
			// No timeout: no deadline, open until the test ends.
			ctx := ekit.Context(t, 0)
			_, hasDeadline := ctx.Deadline()
			ekit.False(t, hasDeadline)
			ekit.NoError(t, ctx.Err())
		})
	})

	t.Run("Eventually", func(t *testing.T) {
		var calls int32
		ekit.Eventually(t, func() bool { return atomic.AddInt32(&calls, 1) >= 3 }, time.Second, time.Millisecond)
	})

	t.Run("Receive", func(t *testing.T) {
		ch := make(chan string, 1)
		ch <- "done"
		ekit.Equal(t, "done", ekit.Receive(t, ch, time.Second))
	})
}
