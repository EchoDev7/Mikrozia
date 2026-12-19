package service

import (
	"testing"
	"time"
)

func TestOverviewPeaksStoreTracksAndExpires24h(t *testing.T) {
	store := &overviewPeaksStore{hydrated: true}
	base := time.Unix(1_700_000_000, 0)

	if got := store.ObserveCPU(base, 42); got != 42 {
		t.Fatalf("cpu peak=%d want 42", got)
	}
	if got := store.ObserveCPU(base.Add(time.Minute), 15); got != 42 {
		t.Fatalf("cpu peak should retain 42, got %d", got)
	}
	if got := store.ObserveMem(base, 64.5); got != 64.5 {
		t.Fatalf("mem peak=%v want 64.5", got)
	}
	if got := store.ObserveDisk(base, 12.3); got != 12.3 {
		t.Fatalf("disk peak=%v want 12.3", got)
	}
	if up, down := store.ObserveNet(base, 1000, 5000); up != 1000 || down != 5000 {
		t.Fatalf("net peak=(%d,%d) want (1000,5000)", up, down)
	}
	if up, down := store.ObserveNet(base.Add(time.Hour), 200, 8000); up != 1000 || down != 8000 {
		t.Fatalf("net peak=(%d,%d) want (1000,8000)", up, down)
	}

	// After >24h, old peaks expire cleanly.
	after25h := base.Add(25*time.Hour + time.Minute)
	if got := store.ObserveCPU(after25h, 11); got != 11 {
		t.Fatalf("expired cpu peak=%d want 11", got)
	}
	if up, down := store.ObserveNet(after25h, 300, 400); up != 300 || down != 400 {
		t.Fatalf("expired net peak=(%d,%d) want (300,400)", up, down)
	}
}
