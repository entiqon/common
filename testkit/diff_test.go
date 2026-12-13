package testkit_test

import (
	"runtime"
	"strings"
	"testing"

	ekit "github.com/entiqon/common/testkit"
)

func TestDiff(t *testing.T) {
	t.Run("Diff", func(t *testing.T) {
		ekit.Equal(t, "", ekit.Diff("id: 1", "id: 1"))
		ekit.Equal(t, "  id: 1\n- name: Ana\n+ name: Eva\n", ekit.Diff("id: 1\nname: Ana", "id: 1\nname: Eva"))

		t.Run("Edge", func(t *testing.T) {
			// Too large to compare line by line: shown as removed, then added,
			// without building the full table (the old code needed ~800 MB here).
			a, b := strings.Repeat("a\n", 10000), strings.Repeat("b\n", 10000)

			var before, after runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&before)
			d := ekit.Diff(a, b)
			runtime.ReadMemStats(&after)

			ekit.True(t, after.TotalAlloc-before.TotalAlloc < 64<<20) // under 64 MB
			ekit.Equal(t, 10000, strings.Count(d, "- a\n"))
			ekit.Equal(t, 10000, strings.Count(d, "+ b\n"))
		})
	})
}
