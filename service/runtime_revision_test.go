package service

import (
	"sync"
	"testing"
	"time"
)

func TestRevisionNeverRollsBackOrLosesConcurrentChanges(t *testing.T) {
	store := NewLastUpdateStore()
	// Simulate the wall clock moving back while several writes finish.
	start := time.Now().Add(time.Minute).UnixMicro()
	store.value.Store(start)
	const writers = 50
	var group sync.WaitGroup
	for range writers {
		group.Go(store.Advance)
	}
	group.Wait()
	if got := store.Get(); got != start+writers {
		t.Fatalf("revision after %d updates = %d, want %d", writers, got, start+writers)
	}
	if got := store.Get(); got != start+writers {
		t.Fatalf("read advanced revision to %d", got)
	}
}
