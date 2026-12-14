package booking

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestConcurrentBookingsForSameRoom(t *testing.T) {
	store := newMemoryStore()
	start := time.Date(2027, time.January, 12, 9, 0, 0, 0, time.UTC)
	candidate := booking{
		roomID:    "atlas",
		organizer: "Анна",
		startsAt:  start,
		endsAt:    start.Add(time.Hour),
	}

	const attempts = 16
	var workers sync.WaitGroup
	begin := make(chan struct{})
	results := make(chan error, attempts)

	for range attempts {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-begin
			_, err := store.create(t.Context(), candidate)
			results <- err
		}()
	}

	close(begin)
	workers.Wait()
	close(results)

	successes := 0
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, errRoomBooked):
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("accepted %d concurrent bookings, want 1", successes)
	}

	adjacent := candidate
	adjacent.startsAt = candidate.endsAt
	adjacent.endsAt = adjacent.startsAt.Add(time.Hour)
	if _, err := store.create(t.Context(), adjacent); err != nil {
		t.Fatalf("could not book an adjacent interval: %v", err)
	}
}
