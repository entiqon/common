package testkit_test

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/entiqon/common/testkit"
)

// The example below shows test code. It is compiled with every test run but
// not executed: it needs the *testing.T of a real test.

func ExampleEventually() {
	var t *testing.T // the *testing.T of your test

	done := make(chan string, 1)
	go func() { done <- "finished" }()

	testkit.Equal(t, "finished", testkit.Receive(t, done, time.Second))

	var ready atomic.Value
	ready.Store(true)
	testkit.Eventually(t, func() bool { return ready.Load() == true }, time.Second, 10*time.Millisecond)
}
