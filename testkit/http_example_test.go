package testkit_test

import (
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/entiqon/common/testkit"
)

func ExampleRoundTripFunc() {
	client := &http.Client{Transport: testkit.RoundTripFunc(
		func(r *http.Request) (*http.Response, error) {
			return testkit.Response(http.StatusOK, `{"ok":true}`), nil
		},
	)}

	resp, err := client.Get("https://api.example.com/health")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	fmt.Println(resp.StatusCode, string(body))

	// Output:
	// 200 {"ok":true}
}

// The example below shows test code. It is compiled with every test run but
// not executed: it needs the *testing.T of a real test.

func ExampleServe() {
	var t *testing.T // the *testing.T of your test

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"name":"Ana"}`))
	})

	rec := testkit.Serve(t, handler, http.MethodPost, "/users",
		map[string]string{"name": "Ana"},
		"Authorization", "Bearer token")

	testkit.Equal(t, http.StatusCreated, rec.Code)
	testkit.JSONEqual(t, `{"name":"Ana"}`, rec.Body.String())
}
