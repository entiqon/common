package testkit_test

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/entiqon/common/testkit"
)

func ExampleNewFakeClock() {
	clock := testkit.NewFakeClock(time.Time{})

	fmt.Println(clock.Now().Format(time.RFC3339))

	clock.Advance(90 * time.Minute)

	fmt.Println(clock.Now().Format(time.RFC3339))

	// Output:
	// 2024-01-01T00:00:00Z
	// 2024-01-01T01:30:00Z
}

// The examples below show test code. They are compiled with every test run,
// so they always match the API, but they are not executed because they need
// the *testing.T of a real test. Assertion examples are in
// assert_example_test.go.

func ExampleEventually() {
	var t *testing.T // the *testing.T of your test

	done := make(chan string, 1)
	go func() { done <- "finished" }()

	testkit.Equal(t, "finished", testkit.Receive(t, done, time.Second))

	var ready atomic.Value
	ready.Store(true)
	testkit.Eventually(t, func() bool { return ready.Load() == true }, time.Second, 10*time.Millisecond)
}

func ExampleEqualFile() {
	var t *testing.T // the *testing.T of your test

	dir := testkit.WriteFiles(t, map[string]string{"in.txt": "hello"})
	out := strings.ToUpper(testkit.ReadFile(t, filepath.Join(dir, "in.txt")))

	// Compares with testdata/upper.txt; run with UPDATE_FILES=1 to create it.
	testkit.EqualFile(t, "upper.txt", []byte(out))
}

func ExampleCases() {
	var t *testing.T // the *testing.T of your test

	testkit.Cases(t, map[string]struct{ in, want string }{
		"lower": {"ana", "ANA"},
		"mixed": {"aNa", "ANA"},
	}, func(t *testing.T, c struct{ in, want string }) {
		testkit.Equal(t, c.want, strings.ToUpper(c.in))
	})
}

func ExampleLogWriter() {
	var t *testing.T // the *testing.T of your test

	// Log output only shows when the test fails or runs with -v.
	logger := log.New(testkit.LogWriter(t), "", 0)
	logger.Printf("processing %d items", 3)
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

func ExampleFailsSoft() {
	var t *testing.T // the *testing.T of your test

	msg := testkit.FailsSoft(t, func(tb testing.TB) {
		testkit.Equal(tb, 1, 2)
	})

	testkit.Contains(t, msg, "expected 1, got 2")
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
