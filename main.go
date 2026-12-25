package main

import (
	"encoding/json"
	"errors"
	"flag"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	file := flag.String("data", "data.json", "path of the JSON data file")
	flag.Parse()

	store, err := OpenStore(*file)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("listening on http://%s (data: %s)", *addr, *file)
	log.Fatal(http.ListenAndServe(*addr, logRequests(newHandler(store))))
}

func newHandler(store *Store) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /rooms", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, store.Rooms())
	})

	mux.HandleFunc("GET /bookings", func(w http.ResponseWriter, r *http.Request) {
		day := r.URL.Query().Get("day")
		if day != "" && !validDay(day) {
			writeError(w, http.StatusBadRequest, "day must be a valid date in YYYY-MM-DD format")
			return
		}
		writeJSON(w, http.StatusOK, store.Bookings(day))
	})

	mux.HandleFunc("POST /bookings", func(w http.ResponseWriter, r *http.Request) {
		var b Booking
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&b); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
			return
		}
		if msg := validate(b); msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
		created, err := store.Add(b)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})

	mux.HandleFunc("DELETE /bookings/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "id must be a number")
			return
		}
		if err := store.Delete(id); err != nil {
			writeStoreError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	return mux
}

// validate returns a message describing the first problem, or "" if b is valid.
func validate(b Booking) string {
	switch {
	case b.RoomID == "":
		return "room_id is required"
	case strings.TrimSpace(b.Title) == "":
		return "title is required"
	case !validDay(b.Day):
		return "day must be a valid date in YYYY-MM-DD format"
	case !validTime(b.Start) || !validTime(b.End):
		return "start and end must be valid times in HH:MM format"
	case b.Start >= b.End:
		return "end must be after start"
	}
	return ""
}

func validDay(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func validTime(s string) bool {
	// time.Parse accepts "9:00", so the length check enforces the leading zero.
	_, err := time.Parse("15:04", s)
	return err == nil && len(s) == 5
}

func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrRoomNotFound), errors.Is(err, ErrBookingNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrConflict):
		writeError(w, http.StatusConflict, err.Error())
	default:
		log.Printf("store error: %v", err)
		writeError(w, http.StatusInternalServerError, "could not save the change")
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL)
		next.ServeHTTP(w, r)
	})
}
