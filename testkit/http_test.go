package testkit_test

import (
	"io"
	"net/http"
	"testing"

	ekit "github.com/entiqon/common/testkit"
)

func TestHTTP(t *testing.T) {
	// echo answers with the request's body and X-Request-ID header.
	echo := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", r.Header.Get("X-Request-ID"))
		_, _ = io.Copy(w, r.Body)
	})

	t.Run("Response", func(t *testing.T) {
		resp := ekit.Response(http.StatusOK, "ok", "X-Request-ID", "1")
		ekit.Equal(t, http.StatusOK, resp.StatusCode)
		ekit.Equal(t, "1", resp.Header.Get("X-Request-ID"))

		t.Run("Edge", func(t *testing.T) {
			// A header with no value is a bug in the test itself.
			ekit.Panics(t, func() { ekit.Response(http.StatusOK, "", "X-Request-ID") })
		})
	})

	t.Run("RoundTripFunc", func(t *testing.T) {
		client := &http.Client{Transport: ekit.RoundTripFunc(func(*http.Request) (*http.Response, error) {
			return ekit.Response(http.StatusOK, "ok"), nil
		})}

		resp, err := client.Get("http://api.invalid/health")
		ekit.NoError(t, err)
		defer resp.Body.Close()
		ekit.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("Serve", func(t *testing.T) {
		rec := ekit.Serve(t, echo, http.MethodPost, "/users", map[string]string{"name": "Ana"}, "X-Request-ID", "1")
		ekit.Equal(t, "1", rec.Header().Get("X-Request-ID"))
		ekit.JSONEqual(t, `{"name":"Ana"}`, rec.Body.String())
	})

	t.Run("Server", func(t *testing.T) {
		srv := ekit.Server(t, echo)

		resp, err := http.Get(srv.URL)
		ekit.NoError(t, err)
		defer resp.Body.Close()
		ekit.Equal(t, http.StatusOK, resp.StatusCode)
	})
}
