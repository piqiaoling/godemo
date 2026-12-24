package counter

import (
	"sync"
	"testing"
)

func TestConcurrentCounters(t *testing.T) {
	var mc MutexCounter
	var ac AtomicCounter
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() {
			for range 100 {
				mc.Add(1)
				ac.Add(1)
			}
		})
	}
	wg.Wait()
	if mc.Value() != 100000 || ac.Value() != 100000 {
		t.Fatalf("mutex=%d, atomic=%d, want 100000", mc.Value(), ac.Value())
	}
}
