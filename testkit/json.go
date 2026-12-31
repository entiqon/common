package testkit

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// DecodeJSON decodes JSON into a T, failing the test immediately on error.
// src may be a *httptest.ResponseRecorder, *http.Response, io.Reader, string
// or []byte.
//
//	user := testkit.DecodeJSON[UserResponse](t, rec)
func DecodeJSON[T any](
	t testing.TB,
	src any,
) T {
	t.Helper()

	var r io.Reader
	switch x := src.(type) {
	case *httptest.ResponseRecorder:
		r = x.Body

	case *http.Response:
		defer func() {
			_ = x.Body.Close()
		}()
		r = x.Body

	case string:
		r = strings.NewReader(x)

	case []byte:
		r = bytes.NewReader(x)

	case io.Reader:
		r = x

	default:
		t.Fatalf("DecodeJSON: unsupported source %T", src)

	}

	var v T
	if err := json.NewDecoder(r).Decode(&v); err != nil {
		t.Fatalf("DecodeJSON: %v", err)
	}

	return v
}

// JSONEqual reports when expected and got are not the same JSON document.
// Key order and whitespace are ignored. Numbers are compared exactly by
// value, so 1, 1.0 and 1e0 are equal, while large integers such as IDs that
// differ in their last digit are not.
func JSONEqual(
	t testing.TB,
	expected string,
	got string,
) {
	t.Helper()

	want, have := decodeJSONPair(t, expected, got)
	if !reflect.DeepEqual(normalizeJSON(want), normalizeJSON(have)) {
		t.Errorf("JSON differs (-expected +got):\n%s",
			Diff(string(MustJSON(t, want)), string(MustJSON(t, have))))
	}
}

// JSONNotEqual reports when notExpected and got are the same JSON document,
// compared the same way as JSONEqual: key order and whitespace are ignored
// and numbers are compared exactly.
func JSONNotEqual(
	t testing.TB,
	notExpected string,
	got string,
) {
	t.Helper()

	notWant, have := decodeJSONPair(t, notExpected, got)
	if reflect.DeepEqual(normalizeJSON(notWant), normalizeJSON(have)) {
		t.Errorf("expected different JSON, got the same:\n%s", MustJSON(t, have))
	}
}

// MustJSON marshals v as indented JSON, failing the test immediately on error.
func MustJSON(
	t testing.TB,
	v any,
) []byte {
	t.Helper()

	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatalf("MustJSON: %v", err)
	}

	return b
}

// canonicalNumber returns n as an exact fraction in lowest terms. Numbers
// with huge exponents are compared as written, so a value like 1e999999999
// cannot make the comparison slow.
func canonicalNumber(n string) jsonNumber {
	if i := strings.IndexAny(n, "eE"); i >= 0 {
		exp, err := strconv.Atoi(n[i+1:])
		if err != nil || exp > 1000 || exp < -1000 {
			return jsonNumber(n)
		}
	}

	r, ok := new(big.Rat).SetString(n)
	if !ok {
		return jsonNumber(n)
	}

	return jsonNumber(r.RatString())
}

// decodeJSONPair decodes both documents with decodeJSONValue, failing the
// test immediately when either is not valid JSON.
func decodeJSONPair(
	t testing.TB,
	expected string,
	got string,
) (any, any) {
	t.Helper()

	want, err := decodeJSONValue(expected)
	if err != nil {
		t.Fatalf("expected value is not valid JSON: %v\n%s", err, expected)
	}
	have, err := decodeJSONValue(got)
	if err != nil {
		t.Fatalf("got value is not valid JSON: %v\n%s", err, got)
	}

	return want, have
}

// decodeJSONValue decodes one JSON document, keeping numbers as json.Number
// so no precision is lost. Like json.Unmarshal, it rejects trailing data.
func decodeJSONValue(s string) (any, error) {
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()

	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("unexpected data after the JSON value")
	}

	return v, nil
}

// jsonNumber is a number in canonical form, kept apart from strings so the
// number 1 never equals the string "1".
type jsonNumber string

// normalizeJSON rewrites every number in v to a canonical exact form.
func normalizeJSON(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = normalizeJSON(e)
		}
		return out

	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = normalizeJSON(e)
		}
		return out

	case json.Number:
		return canonicalNumber(string(x))

	default:
		return v
	}
}
