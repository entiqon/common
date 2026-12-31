package testkit_test

import (
	"testing"

	ekit "github.com/entiqon/common/testkit"
)

func TestJSON(t *testing.T) {
	type lead struct {
		Name string `json:"name"`
	}

	t.Run("DecodeJSON", func(t *testing.T) {
		ekit.Equal(t, "Ana", ekit.DecodeJSON[lead](t, `{"name":"Ana"}`).Name)
	})

	t.Run("JSONEqual", func(t *testing.T) {
		ekit.JSONEqual(t, `{"name":"Ana","tags":[1,2]}`, `{ "tags": [1, 2], "name": "Ana" }`)
		ekit.JSONNotEqual(t, `{"name":"Ana"}`, `{"name":"Eva"}`)

		t.Run("Edge", func(t *testing.T) {
			// One number, spelled differently.
			ekit.JSONEqual(t, `[1, 0.5, 100]`, `[1.0, 5e-1, 1E2]`)
			// IDs past float64 precision.
			ekit.JSONNotEqual(t, `{"id":9007199254740993}`, `{"id":9007199254740992}`)
		})
	})

	t.Run("MustJSON", func(t *testing.T) {
		ekit.Equal(t, "{\n  \"name\": \"Ana\"\n}", string(ekit.MustJSON(t, lead{Name: "Ana"})))
	})
}
