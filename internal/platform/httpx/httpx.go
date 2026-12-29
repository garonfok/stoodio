// Package httpx holds the request and response helpers shared by every
// module's handler. The Read functions write the error response themselves, so
// a handler only has to return when ok is false
package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// ReadUUID reads a UUID from the path, for students and parents
func ReadUUID(w http.ResponseWriter, r *http.Request, param string, name string) (id uuid.UUID, ok bool) {
	id, err := uuid.Parse(r.PathValue(param))
	if err != nil {
		http.Error(w, "Invalid "+name+" ID format", http.StatusBadRequest)
		return uuid.Nil, false
	}
	return id, true
}

// ReadID reads a number from the path, for schedules and lessons
func ReadID(w http.ResponseWriter, r *http.Request, param string, name string) (id int64, ok bool) {
	id, err := strconv.ParseInt(r.PathValue(param), 10, 64)
	if err != nil {
		http.Error(w, "Invalid "+name+" ID format", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

// ReadTimeQuery reads a time from the query string, e.g. ?starts_at=2027-01-04T08:00:00Z
func ReadTimeQuery(w http.ResponseWriter, r *http.Request, name string) (value time.Time, ok bool) {
	value, err := time.Parse(time.RFC3339, r.URL.Query().Get(name))
	if err != nil {
		http.Error(w, name+" is required and must look like 2027-01-04T08:00:00Z", http.StatusBadRequest)
		return time.Time{}, false
	}
	return value, true
}

// ReadOptionalTimeQuery is ReadTimeQuery for a time that can be left out. The value
// is nil if it was
func ReadOptionalTimeQuery(w http.ResponseWriter, r *http.Request, name string) (value *time.Time, ok bool) {
	return readOptionalQuery(w, r, name, time.RFC3339, "2027-01-04T08:00:00Z")
}

// ReadOptionalDateQuery reads a date that can be left out, e.g. ?starts_on=2027-01-04
func ReadOptionalDateQuery(w http.ResponseWriter, r *http.Request, name string) (value *time.Time, ok bool) {
	return readOptionalQuery(w, r, name, time.DateOnly, "2027-01-04")
}

func readOptionalQuery(w http.ResponseWriter, r *http.Request, name string, layout string, example string) (*time.Time, bool) {
	text := r.URL.Query().Get(name)
	if text == "" {
		return nil, true
	}
	value, err := time.Parse(layout, text)
	if err != nil {
		http.Error(w, name+" must look like "+example, http.StatusBadRequest)
		return nil, false
	}
	return &value, true
}

// ReadBody decodes and validates a JSON body
func ReadBody[T interface{ Validate() error }](w http.ResponseWriter, r *http.Request) (body T, ok bool) {
	if err := decodeJSON(w, r, &body); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return body, false
	}
	if err := body.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return body, false
	}
	return body, true
}

func WriteJSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.ErrorContext(r.Context(), "encode response", "error", err)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
