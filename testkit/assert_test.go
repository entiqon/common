package testkit_test

import (
	"os"
	"strings"
	"testing"

	"github.com/entiqon/common/ptr"
	ekit "github.com/entiqon/common/testkit"
)

func TestAssert(t *testing.T) {
	t.Run("Contains", func(t *testing.T) {
		s := "hello, Ana"
		ekit.Contains(t, s, "Ana")
		ekit.NotContains(t, s, "Eva")
	})

	t.Run("DeepEqual", func(t *testing.T) {
		tags := []string{"new", "web"}
		ekit.DeepEqual(t, []string{"new", "web"}, tags)
		ekit.NotDeepEqual(t, []string{"web", "new"}, tags)
	})

	t.Run("Empty", func(t *testing.T) {
		ekit.Empty(t, "")
		ekit.NotEmpty(t, "Ana")

		t.Run("Edge", func(t *testing.T) {
			ekit.Empty(t, nil)
			ekit.Empty(t, 0)
		})
	})

	t.Run("Equal", func(t *testing.T) {
		name := strings.ToUpper("ana")
		ekit.Equal(t, "ANA", name)
		ekit.NotEqual(t, "ana", name)
	})

	t.Run("Len", func(t *testing.T) {
		ekit.Len(t, 2, []string{"Ana", "Eva"})

		t.Run("Edge", func(t *testing.T) {
			ekit.Len(t, 0, nil)
		})
	})

	t.Run("Match", func(t *testing.T) {
		ids := []int{3, 1, 2}
		ekit.Match(t, []int{1, 2, 3}, ids)
		ekit.NotMatch(t, []int{1, 2, 3, 3}, ids)
	})

	t.Run("Nil", func(t *testing.T) {
		var p *int
		ekit.Nil(t, p)
		ekit.NotNil(t, ptr.Of(0))

		t.Run("Edge", func(t *testing.T) {
			var err error = (*os.PathError)(nil)
			ekit.Nil(t, err)
		})
	})

	t.Run("Panics", func(t *testing.T) {
		recovered := ekit.Panics(t, func() { panic("boom") })
		ekit.DeepEqual[any](t, "boom", recovered)
		ekit.NotPanics(t, func() {})
	})

	t.Run("Pointer", func(t *testing.T) {
		score := ptr.Of(80)
		ekit.Pointer(t, 80, score)
		ekit.NotPointer(t, 95, score)
	})

	t.Run("True", func(t *testing.T) {
		s := "hello, Ana"
		ekit.True(t, strings.HasPrefix(s, "hello"))
		ekit.False(t, strings.HasPrefix(s, "bye"))
	})
}
