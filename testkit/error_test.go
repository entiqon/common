package testkit_test

import (
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"testing"

	ekit "github.com/entiqon/common/testkit"
)

func TestError(t *testing.T) {
	t.Run("Error", func(t *testing.T) {
		ekit.Error(t, errors.New("user not found"))
		ekit.NoError(t, nil)
	})

	t.Run("ErrorAs", func(t *testing.T) {
		err := fmt.Errorf("load: %w", &fs.PathError{Op: "open", Path: "users.json", Err: fs.ErrNotExist})
		pathErr := ekit.ErrorAs[*fs.PathError](t, err)
		ekit.Equal(t, "users.json", pathErr.Path)
	})

	t.Run("ErrorContains", func(t *testing.T) {
		err := errors.New("user not found")
		ekit.ErrorContains(t, err, "not found")
		ekit.ErrorNotContains(t, err, "timeout")
	})

	t.Run("ErrorIs", func(t *testing.T) {
		err := fmt.Errorf("load: %w", fs.ErrNotExist)
		ekit.ErrorIs(t, err, fs.ErrNotExist)
	})

	t.Run("MustValue", func(t *testing.T) {
		n := ekit.MustValue(strconv.Atoi("42"))(t)
		ekit.Equal(t, 42, n)
	})
}
