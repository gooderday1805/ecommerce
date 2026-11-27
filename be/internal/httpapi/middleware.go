package httpapi

import (
	"context"
	crand "crypto/rand"
	"encoding/hex"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/keyboard-shop/be/internal/apperr"
	"github.com/keyboard-shop/be/internal/metrics"
)

type ctxKey struct{}

// RequestID lấy request id đã gắn vào context.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}

var validReqID = regexp.MustCompile(`^[A-Za-z0-9._\-]{1,64}$`)

// requestID nhận X-Request-Id từ client/ingress (nếu hợp lệ) hoặc tự sinh, và trả lại trong header.
func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if !validReqID.MatchString(id) {
			b := make([]byte, 8)
			_, _ = crand.Read(b)
			id = hex.EncodeToString(b)
		}
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	n, err := s.ResponseWriter.Write(b)
	s.bytes += n
	return n, err
}

// observe ghi log JSON + metric cho mỗi request. Nhãn route là pattern của chi
// (vd /api/products/{id}) để không bùng nổ cardinality.
func observe(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w}
			defer func() {
				if p := recover(); p != nil {
					handlePanic(log, rec, r, p)
				}
				record(log, rec, r, time.Since(start))
			}()
			next.ServeHTTP(rec, r)
		})
	}
}

func handlePanic(log *slog.Logger, rec *statusRecorder, r *http.Request, p any) {
	log.ErrorContext(r.Context(), "panic", "panic", p, "request_id", RequestID(r.Context()))
	if rec.status == 0 {
		writeJSON(rec, http.StatusInternalServerError,
			errorBody{Error: apperr.Internal("Lỗi hệ thống"), RequestID: RequestID(r.Context())})
	}
}

var probeRoutes = map[string]bool{"/health": true, "/ready": true, "/metrics": true}

func record(log *slog.Logger, rec *statusRecorder, r *http.Request, dur time.Duration) {
	if rec.status == 0 {
		rec.status = http.StatusOK
	}
	route := routeLabel(r)
	metrics.HTTPRequests.WithLabelValues(r.Method, route, strconv.Itoa(rec.status)).Inc()
	metrics.HTTPDuration.WithLabelValues(r.Method, route).Observe(dur.Seconds())

	if probeRoutes[route] {
		return // không spam log probe
	}
	log.Log(r.Context(), levelFor(rec.status), "request",
		"method", r.Method, "path", r.URL.Path, "route", route,
		"status", rec.status, "duration_ms", dur.Milliseconds(), "bytes", rec.bytes,
		"request_id", RequestID(r.Context()),
	)
}

func routeLabel(r *http.Request) string {
	rc := chi.RouteContext(r.Context())
	if rc == nil {
		return "unmatched"
	}
	if p := rc.RoutePattern(); p != "" {
		return p
	}
	// Request bị middleware (vd chaos) trả về trước khi routing → tự tra pattern.
	if rc.Routes != nil {
		if p := rc.Routes.Find(chi.NewRouteContext(), r.Method, r.URL.Path); p != "" {
			return p
		}
	}
	return "unmatched"
}

func levelFor(status int) slog.Level {
	switch {
	case status >= 500:
		return slog.LevelError
	case status >= 400:
		return slog.LevelWarn
	}
	return slog.LevelInfo
}

// chaos cố tình làm chậm / làm lỗi request /api/* (trừ /api/version) để demo alert & rollback.
func chaos(failRate float64, slow time.Duration, log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if failRate == 0 && slow == 0 {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api/version" {
				next.ServeHTTP(w, r)
				return
			}
			if slow > 0 {
				select {
				case <-time.After(slow):
				case <-r.Context().Done():
					return
				}
			}
			if failRate > 0 && rand.Float64() < failRate {
				log.WarnContext(r.Context(), "chaos: injected failure", "request_id", RequestID(r.Context()))
				writeError(w, r, log, apperr.Internal("Injected failure (FAIL_RATE)"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
