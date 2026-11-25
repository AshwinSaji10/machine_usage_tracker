package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"collectionmanager/internal/store"
)

type problem struct {
	status  int
	message string
}

func (p problem) Error() string { return p.message }
func invalid(err error) error   { return problem{400, err.Error()} }

type endpoint func(*http.Request) (int, any, error)

func serve(handle endpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		status, body, err := handle(r.WithContext(ctx))
		if err != nil {
			p := problem{500, "Database operation failed. Check the server log."}
			var known problem
			switch {
			case errors.As(err, &known):
				p = known
			case errors.Is(err, store.ErrScope):
				p = problem{403, "Access outside assigned scope."}
			case errors.Is(err, store.ErrConflict):
				p = problem{409, err.Error()}
			case errors.Is(err, store.ErrCollectionMissing):
				p = problem{404, err.Error()}
			case errors.Is(err, store.ErrInvalidName), errors.Is(err, store.ErrInvalidRecord):
				p = problem{400, err.Error()}
			case errors.Is(err, store.ErrRecordInUse):
				p = problem{409, err.Error()}
			case errors.Is(err, store.ErrRecordMissing):
				p = problem{404, "Record not found."}
			default:
				log.Print(err)
			}
			status, body = p.status, map[string]string{"error": p.message}
		}
		if status == http.StatusNoContent {
			w.WriteHeader(status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(body); err != nil {
			log.Print(err)
		}
	}
}

func decode(r *http.Request, dest any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(dest); err != nil {
		return invalid(fmt.Errorf("invalid JSON: %w", err))
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return problem{400, "Send one JSON object."}
	}
	return nil
}

func withResponse(handle func(http.ResponseWriter, *http.Request) (int, any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		serve(func(r *http.Request) (int, any, error) { return handle(w, r) })(w, r)
	}
}
