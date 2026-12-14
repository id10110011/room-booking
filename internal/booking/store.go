package booking

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"sync"
	"time"
)

var (
	errRoomNotFound = errors.New("room not found")
	errRoomBooked   = errors.New("the room is already booked for part of this interval")
)

type room struct {
	id   string
	name string
}

type booking struct {
	id        string
	roomID    string
	organizer string
	startsAt  time.Time
	endsAt    time.Time
}

type memoryStore struct {
	rooms []room

	mu       sync.Mutex
	bookings map[string]booking
	nextID   uint64
}

func newMemoryStore() *memoryStore {
	return &memoryStore{
		rooms: []room{
			{id: "atlas", name: "Атлас"},
			{id: "orbit", name: "Орбита"},
		},
		bookings: make(map[string]booking),
	}
}

func (s *memoryStore) create(_ context.Context, candidate booking) (booking, error) {
	roomExists := slices.ContainsFunc(s.rooms, func(r room) bool {
		return r.id == candidate.roomID
	})
	if !roomExists {
		return booking{}, errRoomNotFound
	}

	// Checking for overlaps and saving must be one atomic operation.
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, existing := range s.bookings {
		if existing.roomID == candidate.roomID &&
			candidate.startsAt.Before(existing.endsAt) &&
			existing.startsAt.Before(candidate.endsAt) {
			return booking{}, errRoomBooked
		}
	}

	s.nextID++
	candidate.id = strconv.FormatUint(s.nextID, 10)
	s.bookings[candidate.id] = candidate
	return candidate, nil
}

func (s *memoryStore) get(_ context.Context, id string) (booking, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	found, ok := s.bookings[id]
	return found, ok, nil
}

func (s *memoryStore) list(context.Context) ([]room, error) { return s.rooms, nil }
