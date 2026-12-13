package testkit_test

import (
	"errors"
	"io/fs"
	"os"
	"testing"

	"github.com/entiqon/common/testkit"
)

// The examples below follow the order of error.go. They show test code, so
// they are compiled with every test run but not executed: they need the
// *testing.T of a real test.

func ExampleErrorAs() {
	var t *testing.T // the *testing.T of your test

	_, err := os.Open("missing.txt")

	testkit.ErrorIs(t, err, fs.ErrNotExist)

	pathErr := testkit.ErrorAs[*fs.PathError](t, err)
	testkit.Equal(t, "missing.txt", pathErr.Path)
}

func ExampleErrorContains() {
	var t *testing.T // the *testing.T of your test

	err := errors.New("user not found")

	testkit.ErrorContains(t, err, "not found")
	testkit.ErrorNotContains(t, err, "timeout")
}

func ExampleMustValue() {
	var t *testing.T // the *testing.T of your test

	// Stops the test if os.ReadFile returns an error.
	data := testkit.MustValue(os.ReadFile("testdata/input.json"))(t)

	testkit.True(t, len(data) > 0)
}
