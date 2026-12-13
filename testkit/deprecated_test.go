package testkit_test

import (
	"testing"

	ekit "github.com/entiqon/common/testkit"
)

func TestDeprecated(t *testing.T) {
	t.Run("PointerOf", func(t *testing.T) {
		ekit.Equal(t, 80, *ekit.PointerOf(80))
	})
}
