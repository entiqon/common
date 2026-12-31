package testkit_test

import (
	"fmt"

	"github.com/entiqon/common/testkit"
)

func ExampleDiff() {
	fmt.Print(testkit.Diff("id: 1\nname: Ana", "id: 1\nname: Eva"))

	// Output:
	//   id: 1
	// - name: Ana
	// + name: Eva
}
