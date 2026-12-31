package testkit_test

import (
	"errors"
	"testing"

	ekit "github.com/entiqon/common/testkit"
)

func TestRecord(t *testing.T) {
	t.Run("FailsHard", func(t *testing.T) {
		msg := ekit.FailsHard(t, func(tb testing.TB) { ekit.NoError(tb, errors.New("boom")) })
		ekit.Contains(t, msg, "boom")
	})

	t.Run("FailsSoft", func(t *testing.T) {
		msg := ekit.FailsSoft(t, func(tb testing.TB) { ekit.Equal(tb, 1, 2) })
		ekit.Contains(t, msg, "expected 1, got 2")
	})

	t.Run("Passes", func(t *testing.T) {
		ekit.Passes(t, func(tb testing.TB) { ekit.Equal(tb, 1, 1) })
	})

	t.Run("Record", func(t *testing.T) {
		r := ekit.Record(t, func(tb testing.TB) {
			tb.Error("first")
			tb.Error("second")
		})
		ekit.True(t, r.Failed())
		ekit.False(t, r.Stopped())
		ekit.Equal(t, "first\nsecond", r.Message())

		ekit.True(t, ekit.Record(t, func(tb testing.TB) { tb.FailNow() }).Stopped())
		ekit.True(t, ekit.Record(t, func(tb testing.TB) { tb.Skip() }).Skipped())

		t.Run("Edge", func(t *testing.T) {
			// A panic in the helper is recorded instead of crashing the test binary.
			r := ekit.Record(t, func(tb testing.TB) { panic("boom") })
			ekit.True(t, r.Panicked())
			ekit.Contains(t, r.Message(), "panic: boom")
		})
	})
}
