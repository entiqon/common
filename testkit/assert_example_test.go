package testkit_test

import (
	"encoding/json"
	"errors"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/entiqon/common/ptr"
	"github.com/entiqon/common/testkit"
)

// The examples below follow the order of assert.go: alphabetical, with each
// assertion's opposite right after it. They show test code, so they are
// compiled with every test run but not executed: they need the *testing.T of
// a real test.

func ExampleContains() {
	var t *testing.T // the *testing.T of your test

	greeting := "Hello, Ana"

	testkit.Contains(t, greeting, "Ana")
	testkit.NotContains(t, greeting, "Eva")
}

func ExampleDeepEqual() {
	var t *testing.T // the *testing.T of your test

	tags := strings.Split("new,web", ",")

	testkit.DeepEqual(t, []string{"new", "web"}, tags)
	testkit.NotDeepEqual(t, []string{"web", "new"}, tags) // order matters
}

func ExampleEmpty() {
	var t *testing.T // the *testing.T of your test

	testkit.Empty(t, strings.TrimSpace("   "))

	// NotEmpty stops the test when the value is empty, so the next line
	// can read from it safely.
	fields := strings.Fields("Ana Eva")
	testkit.NotEmpty(t, fields)
	testkit.Equal(t, "Ana", fields[0])
}

func ExampleEqual() {
	var t *testing.T // the *testing.T of your test

	testkit.Equal(t, "ANA", strings.ToUpper("ana"))
	testkit.NotEqual(t, "ana", strings.ToUpper("ana"))
}

func ExampleLen() {
	var t *testing.T // the *testing.T of your test

	testkit.Len(t, 3, strings.Split("a,b,c", ","))
	testkit.Len(t, 0, nil) // an untyped nil has length 0
}

func ExampleMatch() {
	var t *testing.T // the *testing.T of your test

	ids := []int{3, 1, 2}

	testkit.Match(t, []int{1, 2, 3}, ids)       // same elements, any order
	testkit.NotMatch(t, []int{1, 2, 3, 3}, ids) // duplicates count
}

func ExampleNil() {
	var t *testing.T // the *testing.T of your test

	var data map[string]string
	err := json.Unmarshal([]byte(`{"name":"Ana"}`), &data)

	testkit.Nil(t, err)

	// NotNil stops the test when the value is nil, so the next line can
	// use it safely.
	testkit.NotNil(t, data)
	testkit.Equal(t, "Ana", data["name"])
}

func ExamplePanics() {
	var t *testing.T // the *testing.T of your test

	recovered := testkit.Panics(t, func() {
		panic("invalid state")
	})
	testkit.DeepEqual[any](t, "invalid state", recovered)

	testkit.NotPanics(t, func() {
		_, _ = strconv.Atoi("not a number") // returns an error, does not panic
	})
}

func ExamplePointer() {
	var t *testing.T // the *testing.T of your test

	type lead struct{ Score *int }
	before := lead{Score: ptr.Of(80)}
	after := lead{Score: ptr.Of(95)}

	// Both stop the test when the pointer is nil.
	testkit.Pointer(t, 80, before.Score)
	testkit.NotPointer(t, 80, after.Score)
}

func ExampleTrue() {
	var t *testing.T // the *testing.T of your test

	names := []string{"Ana", "Eva"}

	testkit.True(t, sort.StringsAreSorted(names))
	testkit.False(t, errors.Is(nil, errors.New("x")))
}
