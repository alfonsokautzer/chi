package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestLoggerContextPropagationWithClone(t *testing.T) {
	r := chi.NewRouter()

	var capturedLoggerVal any

	r.Use(RequestID) // Inject RequestID into context
	r.Use(Logger)    // Logger that uses RequestID

	// Simulating a middleware that clones the request
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Clone request with a derived context
			newCtx := context.WithValue(r.Context(), "custom-key", "custom-val")
			clonedReq := r.Clone(newCtx)
			next.ServeHTTP(w, clonedReq)
		})
	})

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		// Retrieve the request ID or logger from context
		capturedLoggerVal = r.Context().Value(RequestIDKey)
		_ = GetLogEntry(r) // Triggers request pointer update
		w.Write([]byte("OK"))
	})

	ts := httptest.NewServer(r)
	defer ts.Close()

	res, err := http.Get(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	if capturedLoggerVal == nil || capturedLoggerVal == "" {
		t.Error("Expected RequestID to be propagated to the handler, but it was lost after cloning")
	}
}
