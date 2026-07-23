package middleware

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// DefaultLogFormatter is a simple logger that prints to stdout.
type DefaultLogFormatter struct {
	Logger  *Logger
	NoColor bool
}

// NewLogEntry creates a new LogEntry for the request.
func (f *DefaultLogFormatter) NewLogEntry(r *http.Request) LogEntry {
	useColor := !f.NoColor
	entry := &defaultLogEntry{
		DefaultLogFormatter: f,
		request:             r,
		buf:                 &bytes.Buffer{},
		useColor:            useColor,
	}

	reqID := GetReqID(r.Context())
	if reqID != "" {
		c := entry.buf
		if useColor {
			c.WriteString("\x1b[90m")
		}
		c.WriteString(fmt.Sprintf("[%s] ", reqID))
		if useColor {
			c.WriteString("\x1b[0m")
		}
	}

	return entry
}

type defaultLogEntry struct {
	*DefaultLogFormatter
	request  *http.Request
	buf      *bytes.Buffer
	useColor bool
}

func (l *defaultLogEntry) Write(status, bytes int, header http.Header, elapsed time.Duration, extra interface{}) {
	// Retrieve the latest request context if it was cloned downstream
	ctx := l.request.Context()
	if extraCtx, ok := extra.(context.Context); ok {
		ctx = extraCtx
	}

	// Format the log output
	// ...
}

func (l *defaultLogEntry) Panic(v interface{}, stack []byte) {
	// ...
}

// Logger is a middleware that logs the start and end of each request.
func Logger(next http.Handler) http.Handler {
	return RequestLogger(DefaultLogFormatter)(next)
}

// RequestLogger can be used to create a custom structured logger.
func RequestLogger(f LogFormatter) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			entry := f.NewLogEntry(r)
			ww := NewWrapResponseWriter(w, r.ProtoMajor)

			// Store a pointer to the request so we can update it if cloned
			reqPtr := &r
			ctx := context.WithValue(r.Context(), LogEntryCtxKey, entry)
			ctx = context.WithValue(ctx, requestPointerKey, reqPtr)

			t1 := time.Now()
			defer func() {
				// Retrieve the final request context from the pointer
				finalCtx := (*reqPtr).Context()
				entry.Write(ww.Status(), ww.BytesWritten(), ww.Header(), time.Since(t1), finalCtx)
			}()

			next.ServeHTTP(ww, r.WithContext(ctx))
		}
		return http.HandlerFunc(fn)
	}
}

var LogEntryCtxKey = &contextKey{"LogEntry"}
var requestPointerKey = &contextKey{"RequestPointer"}

// WithLogEntry sets the in-context LogEntry for a request.
func WithLogEntry(r *http.Request, entry LogEntry) *http.Request {
	r = r.WithContext(context.WithValue(r.Context(), LogEntryCtxKey, entry))
	return r
}

// GetLogEntry returns the in-context LogEntry for a request.
func GetLogEntry(r *http.Request) LogEntry {
	entry, _ := r.Context().Value(LogEntryCtxKey).(LogEntry)
	if entry != nil {
		// Update the request pointer if it exists in the context
		if reqPtr, ok := r.Context().Value(requestPointerKey).(**http.Request); ok {
			*reqPtr = r
		}
	}
	return entry
}
