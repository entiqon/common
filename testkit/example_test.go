package testkit_test

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"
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
