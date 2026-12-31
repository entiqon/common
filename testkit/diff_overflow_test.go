package testkit_test

import (
	"strings"
	"testing"

	"github.com/entiqon/common/testkit"
)

func TestDiffOverflow32Bit(t *testing.T) {
	a := strings.Repeat("a\n", 65534) + "a"
	b := strings.Repeat("b\n", 65534) + "b"
	testkit.Contains(t, testkit.Diff(a, b), "+ b")
}
