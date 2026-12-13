package testkit_test

import (
	"testing"

	"github.com/entiqon/common/testkit"
)

// The examples below show test code. They are compiled with every test run
// but not executed: they need the *testing.T of a real test.

func ExampleFailsSoft() {
	var t *testing.T // the *testing.T of your test

	msg := testkit.FailsSoft(t, func(tb testing.TB) {
		testkit.Equal(tb, 1, 2)
	})

	testkit.Contains(t, msg, "expected 1, got 2")
}

func ExamplePasses() {
	var t *testing.T // the *testing.T of your test

	// Your own helper.
	nonEmpty := func(tb testing.TB, s string) {
		tb.Helper()
		if s == "" {
			tb.Fatal("string is empty")
		}
	}

	testkit.Passes(t, func(tb testing.TB) { nonEmpty(tb, "ok") })

	msg := testkit.FailsHard(t, func(tb testing.TB) { nonEmpty(tb, "") })
	testkit.Contains(t, msg, "empty")
}

func ExampleRecord() {
	var t *testing.T // the *testing.T of your test

	r := testkit.Record(t, func(tb testing.TB) {
		tb.Error("first problem")
		tb.Error("second problem")
	})

	testkit.False(t, r.Stopped())
	testkit.Equal(t, "first problem\nsecond problem", r.Message())

	r = testkit.Record(t, func(tb testing.TB) { tb.Skip("no database") })
	testkit.True(t, r.Skipped())
}
