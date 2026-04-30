package middleware

import (
	"net/http"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"
)

func ZerologLogger(log zerolog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := newWrappedWriter(w)
			start := time.Now()

			defer func() {
				// recover from potential panic in status capture
				status := ww.status

				entry := log.Info().
					Str("method", r.Method).
					Str("path", r.URL.Path).
					Str("query", r.URL.RawQuery).
					Str("ip", r.RemoteAddr).
					Str("request_id", chimiddleware.GetReqID(r.Context())).
					Int("status", status).
					Dur("latency_ms", time.Since(start))

				// switch log level based on status code
				switch {
				case status >= 500:
					entry = log.Error().
						Str("method", r.Method).
						Str("path", r.URL.Path).
						Str("query", r.URL.RawQuery).
						Str("ip", r.RemoteAddr).
						Str("request_id", chimiddleware.GetReqID(r.Context())).
						Int("status", status).
						Dur("latency_ms", time.Since(start))
				case status >= 400:
					entry = log.Warn().
						Str("method", r.Method).
						Str("path", r.URL.Path).
						Str("query", r.URL.RawQuery).
						Str("ip", r.RemoteAddr).
						Str("request_id", chimiddleware.GetReqID(r.Context())).
						Int("status", status).
						Dur("latency_ms", time.Since(start))
				}

				entry.Msg("request")
			}()

			next.ServeHTTP(ww, r)
		})
	}
}

type wrappedWriter struct {
	http.ResponseWriter
	status int
}

func newWrappedWriter(w http.ResponseWriter) *wrappedWriter {
	return &wrappedWriter{ResponseWriter: w, status: http.StatusOK}
}

func (ww *wrappedWriter) WriteHeader(code int) {
	ww.status = code
	ww.ResponseWriter.WriteHeader(code)
}
