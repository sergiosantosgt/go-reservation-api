package main

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := newHandler(store)

	booking := func(room, day, start, end string) string {
		return `{"room_id":"` + room + `","day":"` + day + `","start":"` + start + `","end":"` + end + `","title":"Daily"}`
	}
	// Steps run in order and share state.
	steps := []struct {
		name, method, url, body string
		status                  int
		contains                string
	}{
		{"list rooms", "GET", "/rooms", "", 200, `"ipanema"`},
		{"empty day is an array", "GET", "/bookings?day=2027-01-10", "", 200, "[]"},
		{"create", "POST", "/bookings", booking("ipanema", "2027-01-10", "09:00", "10:00"), 201, `"id":1`},
		{"overlap", "POST", "/bookings", booking("ipanema", "2027-01-10", "09:30", "10:30"), 409, "already booked"},
		{"back to back", "POST", "/bookings", booking("ipanema", "2027-01-10", "10:00", "11:00"), 201, `"id":2`},
		{"other room", "POST", "/bookings", booking("maracana", "2027-01-10", "09:00", "10:00"), 201, `"id":3`},
		{"unknown room", "POST", "/bookings", booking("nope", "2027-01-10", "09:00", "10:00"), 404, "room not found"},
		{"bad date", "POST", "/bookings", booking("ipanema", "2027-02-30", "09:00", "10:00"), 400, "day"},
		{"bad time", "POST", "/bookings", booking("ipanema", "2027-01-10", "9:00", "10:00"), 400, "HH:MM"},
		{"end before start", "POST", "/bookings", booking("ipanema", "2027-01-10", "12:00", "11:00"), 400, "end must be after"},
		{"bad json", "POST", "/bookings", "{", 400, "invalid JSON"},
		{"bad day filter", "GET", "/bookings?day=tomorrow", "", 400, "day"},
		{"other day", "GET", "/bookings?day=2027-01-11", "", 200, "[]"},
		{"cancel", "DELETE", "/bookings/1", "", 204, ""},
		{"cancel again", "DELETE", "/bookings/1", "", 404, "booking not found"},
		{"slot is free again", "POST", "/bookings", booking("ipanema", "2027-01-10", "09:00", "10:00"), 201, `"id":4`},
	}
	for _, s := range steps {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(s.method, s.url, strings.NewReader(s.body)))
		if rec.Code != s.status || !strings.Contains(rec.Body.String(), s.contains) {
			t.Errorf("%s: got %d %s, want %d containing %q", s.name, rec.Code, rec.Body, s.status, s.contains)
		}
	}

	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(reopened.Bookings("2027-01-10")); got != 3 {
		t.Errorf("after reopening: got %d bookings, want 3", got)
	}
}
