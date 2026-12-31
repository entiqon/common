package testkit

import "github.com/entiqon/common/ptr"

// PointerOf returns a pointer to v.
//
// Deprecated: Use ptr.Of from github.com/entiqon/common/ptr instead. PointerOf
// is not an assertion and duplicates it. It will be removed in v2.0.0.
func PointerOf[T any](v T) *T {
	return ptr.Of(v)
}
