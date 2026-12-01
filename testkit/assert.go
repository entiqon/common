package testkit

import (
	"fmt"
	"reflect"
	"runtime/debug"
	"strings"
	"testing"
)

// Contains reports when s does not contain substr.
func Contains(
	t testing.TB,
	s string,
	substr string,
) {
	t.Helper()

	if !strings.Contains(s, substr) {
		t.Errorf("expected %q to contain %q", s, substr)
	}
}

// NotContains reports when s contains substr.
func NotContains(
	t testing.TB,
	s string,
	substr string,
) {
	t.Helper()

	if strings.Contains(s, substr) {
		t.Errorf("expected %q not to contain %q", s, substr)
	}
}

// DeepEqual reports when expected and got are not deeply equal. Use it
// for slices, maps and structs that Equal cannot compare. Multi-line
// strings are shown as a line diff.
func DeepEqual[T any](
	t testing.TB,
	expected T,
	got T,
) {
	t.Helper()

	if reflect.DeepEqual(expected, got) {
		return
	}

	if want, have, ok := multiline(expected, got); ok {
		t.Errorf("values differ (-expected +got):\n%s", Diff(want, have))
		return
	}

	t.Errorf("values differ\nexpected: %#v\n     got: %#v", expected, got)
}

// NotDeepEqual reports when notExpected and got are deeply equal. Use it for
// slices, maps and structs that NotEqual cannot compare.
func NotDeepEqual[T any](
	t testing.TB,
	notExpected T,
	got T,
) {
	t.Helper()

	if reflect.DeepEqual(notExpected, got) {
		t.Errorf("expected a value other than %#v", got)
	}
}

// Empty reports when v is not nil, a zero value or of length 0.
func Empty(
	t testing.TB,
	v any,
) {
	t.Helper()

	if !isEmpty(v) {
		t.Errorf("expected empty, got %#v", v)
	}
}

// NotEmpty fails the test immediately when v is nil, a zero value or of
// length 0, since code after it usually reads from v (such as items[0]).
func NotEmpty(
	t testing.TB,
	v any,
) {
	t.Helper()

	if isEmpty(v) {
		t.Fatalf("expected a non-empty value, got %#v", v)
	}
}

// Equal reports when expected and actual values differ. Strings are shown
// quoted, so differences in spaces and newlines are visible, and multi-line
// strings are shown as a line diff.
func Equal[T comparable](
	t testing.TB,
	expected T,
	got T,
) {
	t.Helper()

	if expected == got {
		return
	}

	if want, have, ok := multiline(expected, got); ok {
		t.Errorf("values differ (-expected +got):\n%s", Diff(want, have))
		return
	}

	t.Errorf("expected %s, got %s", format(expected), format(got))
}

// NotEqual reports when got equals the value it must differ from.
func NotEqual[T comparable](
	t testing.TB,
	notExpected T,
	got T,
) {
	t.Helper()

	if notExpected == got {
		t.Errorf("expected a value other than %s", format(got))
	}
}

// Len reports when v (a string, slice, array, map or channel) does not
// have the expected length. An untyped nil has length 0.
func Len(
	t testing.TB,
	expected int,
	v any,
) {
	t.Helper()

	if v == nil {
		if expected != 0 {
			t.Errorf("expected length %d, got nil", expected)
		}
		return
	}

	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.String, reflect.Slice, reflect.Array, reflect.Map, reflect.Chan:
		if rv.Len() != expected {
			t.Errorf("expected length %d, got %d: %#v", expected, rv.Len(), v)
		}
	default:
		t.Fatalf("Len: %T has no length", v)
	}
}

// Match reports when expected and got do not hold the same
// elements, ignoring order. Duplicates are counted.
func Match[T any](
	t testing.TB,
	expected []T,
	got []T,
) {
	t.Helper()

	if missing, extra := matchElements(expected, got); len(missing) > 0 || len(extra) > 0 {
		t.Errorf("elements differ\nmissing: %#v\n  extra: %#v", missing, extra)
	}
}

// NotMatch reports when notExpected and got hold the same elements, ignoring
// order. Duplicates are counted, so []int{1, 1, 2} and []int{1, 2} differ.
func NotMatch[T any](
	t testing.TB,
	notExpected []T,
	got []T,
) {
	t.Helper()

	if missing, extra := matchElements(notExpected, got); len(missing) == 0 && len(extra) == 0 {
		t.Errorf("expected different elements, got the same (ignoring order): %#v", got)
	}
}

// Nil reports when v is not nil. A nil pointer, map, slice, channel or
// func stored in an interface counts as nil.
func Nil(
	t testing.TB,
	v any,
) {
	t.Helper()

	if !isNil(v) {
		t.Errorf("expected nil, got %#v", v)
	}
}

// NotNil fails the test immediately when v is nil, since code after it
// usually dereferences v.
func NotNil(
	t testing.TB,
	v any,
) {
	t.Helper()

	if isNil(v) {
		t.Fatal("expected a non-nil value, got nil")
	}
}

// Panics reports when fn does not panic, and returns the recovered value.
func Panics(
	t testing.TB,
	fn func(),
) (recovered any) {
	t.Helper()

	panicked := true
	func() {
		defer func() { recovered = recover() }()
		fn()
		panicked = false
	}()

	if !panicked {
		t.Error("expected a panic, function returned normally")
	}

	return recovered
}

// NotPanics reports when fn panics, with the panic value and stack trace. The
// panic is recovered, so the test keeps going.
func NotPanics(
	t testing.TB,
	fn func(),
) {
	t.Helper()

	var (
		recovered any
		stack     []byte
	)
	panicked := true
	func() {
		defer func() {
			if panicked {
				recovered = recover()
				stack = debug.Stack()
			}
		}()
		fn()
		panicked = false
	}()

	if panicked {
		t.Errorf("expected no panic, got: %v\n%s", recovered, stack)
	}
}

// Pointer fails the test immediately when got is nil, and reports when
// the value it points to differs from expected.
func Pointer[T comparable](
	t testing.TB,
	expected T,
	got *T,
) {
	t.Helper()

	if got == nil {
		t.Fatalf("expected %s, got nil", format(expected))
	}

	Equal(t, expected, *got)
}

// NotPointer fails the test immediately when got is nil, and reports when
// the value it points to equals notExpected. It is the opposite of Pointer:
// both stop on nil, since a value is expected in either case.
func NotPointer[T comparable](
	t testing.TB,
	notExpected T,
	got *T,
) {
	t.Helper()

	if got == nil {
		t.Fatalf("expected a value other than %s, got nil", format(notExpected))
	}

	NotEqual(t, notExpected, *got)
}

// True reports when cond is false.
func True(
	t testing.TB,
	cond bool,
) {
	t.Helper()

	if !cond {
		t.Error("expected true, got false")
	}
}

// False reports when cond is true.
func False(
	t testing.TB,
	cond bool,
) {
	t.Helper()

	if cond {
		t.Error("expected false, got true")
	}
}

// format shows strings (including named string types) quoted, and any other
// value with %v.
func format(v any) string {
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.String {
		return fmt.Sprintf("%q", rv.String())
	}

	return fmt.Sprintf("%v", v)
}

// multiline returns both values as strings when they are strings (including
// named string types) and at least one has two or more lines. A single line
// with a trailing newline does not count: quoting shows that difference better.
func multiline(expected, got any) (string, string, bool) {
	a, b := reflect.ValueOf(expected), reflect.ValueOf(got)
	if a.Kind() != reflect.String || b.Kind() != reflect.String {
		return "", "", false
	}
	want, have := a.String(), b.String()

	return want, have, hasLines(want) || hasLines(have)
}

// hasLines reports whether s has two or more lines, ignoring one trailing
// newline.
func hasLines(s string) bool {
	return strings.Contains(strings.TrimSuffix(s, "\n"), "\n")
}

// isEmpty reports whether v is nil (see isNil), has length 0 (a string,
// slice, array, map or channel), or is the zero value of its type.
func isEmpty(v any) bool {
	if isNil(v) {
		return true
	}

	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.String, reflect.Slice, reflect.Array, reflect.Map, reflect.Chan:
		return rv.Len() == 0
	default:
		return rv.IsZero()
	}
}

// isNil reports whether v is nil: an untyped nil, or a nil channel, func,
// interface, map, pointer, slice or unsafe pointer stored in v, so a typed
// nil inside an interface counts as nil.
func isNil(v any) bool {
	if v == nil {
		return true
	}

	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return rv.IsNil()
	default:
		return false
	}
}

// matchElements pairs each element of expected with an equal, unused element
// of got, and returns those left over on each side.
func matchElements[T any](expected, got []T) (missing, extra []T) {
	used := make([]bool, len(got))
outer:
	for _, want := range expected {
		for i, have := range got {
			if !used[i] && reflect.DeepEqual(want, have) {
				used[i] = true
				continue outer
			}
		}
		missing = append(missing, want)
	}

	for i, have := range got {
		if !used[i] {
			extra = append(extra, have)
		}
	}

	return missing, extra
}
