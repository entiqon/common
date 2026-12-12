package testkit_test

import (
	"strings"
	"testing"

	ekit "github.com/entiqon/common/testkit"
)

func TestDiff(t *testing.T) {
	t.Run("Diff", func(t *testing.T) {
		ekit.Equal(t, "", ekit.Diff("id: 1", "id: 1"))
		ekit.Equal(t, "  id: 1\n- name: Ana\n+ name: Eva\n", ekit.Diff("id: 1\nname: Ana", "id: 1\nname: Eva"))

		t.Run("Edge", func(t *testing.T) {
			// Too large to compare line by line: shown as removed, then added.
			d := ekit.Diff(strings.Repeat("a\n", 3000), strings.Repeat("b\n", 3000))
			ekit.Equal(t, 3000, strings.Count(d, "- a\n"))
			ekit.Equal(t, 3000, strings.Count(d, "+ b\n"))
		})
	})
}
