package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"sync"
)

var (
	ErrRoomNotFound    = errors.New("room not found")
	ErrBookingNotFound = errors.New("booking not found")
	ErrConflict        = errors.New("room is already booked at that time")
)

type Room struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Capacity int    `json:"capacity"`
}

// Booking times use fixed-width formats (YYYY-MM-DD and HH:MM), so comparing
// them as strings gives chronological order.
type Booking struct {
	ID     int    `json:"id"`
	RoomID string `json:"room_id"`
	Day    string `json:"day"`
	Start  string `json:"start"`
	End    string `json:"end"`
	Title  string `json:"title"`
}

type data struct {
	NextID   int       `json:"next_id"`
	Rooms    []Room    `json:"rooms"`
	Bookings []Booking `json:"bookings"`
}

// Store keeps everything in memory and rewrites the JSON file on each change.
type Store struct {
	mu   sync.Mutex
	path string
	data data
}

// OpenStore loads the file at path, creating it with sample rooms if missing.
func OpenStore(path string) (*Store, error) {
	s := &Store{path: path}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, s.save(data{
			NextID: 1,
			Rooms: []Room{
				{ID: "ipanema", Name: "Ipanema", Capacity: 4},
				{ID: "copacabana", Name: "Copacabana", Capacity: 8},
				{ID: "maracana", Name: "Maracanã", Capacity: 20},
			},
			Bookings: []Booking{},
		})
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &s.data); err != nil {
		return nil, fmt.Errorf("invalid data file %s: %w", path, err)
	}
	return s, nil
}

func (s *Store) Rooms() []Room {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Room{}, s.data.Rooms...)
}

// Bookings returns the bookings of a day, or all of them if day is empty.
func (s *Store) Bookings(day string) []Booking {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := []Booking{}
	for _, b := range s.data.Bookings {
		if day == "" || b.Day == day {
			result = append(result, b)
		}
	}
	slices.SortFunc(result, func(a, b Booking) int {
		return strings.Compare(a.Day+a.Start, b.Day+b.Start)
	})
	return result
}

func (s *Store) Add(b Booking) (Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !slices.ContainsFunc(s.data.Rooms, func(r Room) bool { return r.ID == b.RoomID }) {
		return Booking{}, ErrRoomNotFound
	}
	for _, other := range s.data.Bookings {
		// Back-to-back bookings (one ends when the other starts) are allowed.
		if other.RoomID == b.RoomID && other.Day == b.Day && b.Start < other.End && other.Start < b.End {
			return Booking{}, ErrConflict
		}
	}
	next := s.data
	b.ID = max(next.NextID, 1)
	next.NextID = b.ID + 1
	next.Bookings = append(slices.Clone(s.data.Bookings), b)
	return b, s.save(next)
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.data.Bookings, func(b Booking) bool { return b.ID == id })
	if i < 0 {
		return ErrBookingNotFound
	}
	next := s.data
	next.Bookings = slices.Delete(slices.Clone(s.data.Bookings), i, i+1)
	return s.save(next)
}

// save writes to a temporary file and renames it, so a crash never leaves a
// half-written data file. Memory is updated only if the write succeeds.
func (s *Store) save(next data) error {
	raw, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return err
	}
	s.data = next
	return nil
}
