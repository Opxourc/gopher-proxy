package backend

import (
	"sync"
	"testing"
)

func TestBackendCloneCopiesRuntimeState(t *testing.T) {
	be, err := NewBackend("http://backend.example", 1)
	if err != nil {
		t.Fatal(err)
	}

	if got := be.State(); got != StateOnline {
		t.Fatalf("new backend state = %q, want %q", got, StateOnline)
	}

	be.Weight = 3
	be.SetState(StateOffline)
	be.IncInFlight()
	be.AddScore(-2)

	cloned := be.clone()

	if cloned.ID != be.ID || cloned.Weight != 3 {
		t.Error("clone did not preserve ID and weight")
	}
	if got := cloned.State(); got != StateOffline {
		t.Errorf("cloned state = %q, want %q", got, StateOffline)
	}
	if got := cloned.Inflight(); got != 1 {
		t.Errorf("cloned inflight = %d, want 1", got)
	}
	if got := cloned.AddScore(3); got != 1 {
		t.Errorf("cloned score after adding 3 = %d, want 1", got)
	}
	if got := be.score.Load(); got != -2 {
		t.Errorf("original score after changing clone = %d, want -2", got)
	}
}

func TestConcurrentDecrementDoesNotUnderflow(t *testing.T) {
	var be Backend

	if got := be.State(); got != StateOffline {
		t.Fatalf("zero-value backend state = %q, want %q", got, StateOffline)
	}

	for range 100 {
		be.IncInFlight()

		start := make(chan struct{})
		var requests sync.WaitGroup

		for range 8 {
			requests.Go(func() {
				<-start
				be.DecInFlight()
			})
		}

		close(start)
		requests.Wait()

		if got := be.Inflight(); got != 0 {
			t.Fatalf("inflight after concurrent decrements = %d, want 0", got)
		}
	}
}
