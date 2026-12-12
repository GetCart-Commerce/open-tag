// Package middleware provides shared request handling policies.
package middleware

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5/middleware"

	platformerrors "github.com/GetCart-Commerce/open-tag/internal/platform/errors"
)

const RequestIDHeader = "X-Request-ID"

type requestIDKey struct{}

func ID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)
		if !validID(id) {
			id = "req_" + rand.Text()
		}
		w.Header().Set(RequestIDHeader, id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id)))
	})
}

func validID(id string) bool {
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	for _, b := range []byte(id) {
		if ('a' <= b && b <= 'z') || ('A' <= b && b <= 'Z') || ('0' <= b && b <= '9') ||
			b == '-' || b == '_' || b == '.' {
			continue
		}
		return false
	}
	return true
}

func Recover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			wrapped := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			defer func() {
				if recovered := recover(); recovered != nil {
					if recovered == http.ErrAbortHandler {
						panic(recovered)
					}
					logger.ErrorContext(r.Context(), "handler panic", "request_id", ID(r.Context()))
					if wrapped.Status() != 0 {
						panic(http.ErrAbortHandler)
					}
					platformerrors.Write(wrapped, http.StatusInternalServerError, platformerrors.AppError{
						Code: "INTERNAL_ERROR", Message: "An unexpected error occurred.",
					})
				}
			}()
			next.ServeHTTP(wrapped, r)
		})
	}
}

func LimitBody(bytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.ContentLength > bytes {
				platformerrors.Write(w, http.StatusRequestEntityTooLarge, platformerrors.AppError{
					Code: "BODY_TOO_LARGE", Message: "The request body exceeds the maximum size.",
				})
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, bytes)
			next.ServeHTTP(w, r)
		})
	}
}

var corsMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
var corsHeaders = []string{"authorization", "content-type", "x-request-id"}

func CORS(origins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			preflight := r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""
			origin := r.Header.Get("Origin")
			w.Header().Add("Vary", "Origin")
			if preflight {
				w.Header().Add("Vary", "Access-Control-Request-Method")
				w.Header().Add("Vary", "Access-Control-Request-Headers")
			}
			if origin == "" || !slices.Contains(origins, origin) {
				if preflight {
					rejectPreflight(w)
					return
				}
				next.ServeHTTP(w, r)
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Expose-Headers", RequestIDHeader)
			if !preflight {
				next.ServeHTTP(w, r)
				return
			}
			if !slices.Contains(corsMethods, r.Header.Get("Access-Control-Request-Method")) ||
				!allowedHeaders(r.Header.Get("Access-Control-Request-Headers")) {
				rejectPreflight(w)
				return
			}

			w.Header().Set("Access-Control-Allow-Methods", strings.Join(corsMethods, ", "))
			w.Header().Set("Access-Control-Allow-Headers", strings.Join(corsHeaders, ", "))
			w.WriteHeader(http.StatusNoContent)
		})
	}
}

func allowedHeaders(value string) bool {
	if value == "" {
		return true
	}
	for header := range strings.SplitSeq(value, ",") {
		if !slices.Contains(corsHeaders, strings.ToLower(strings.TrimSpace(header))) {
			return false
		}
	}
	return true
}

func rejectPreflight(w http.ResponseWriter) {
	platformerrors.Write(w, http.StatusForbidden, platformerrors.AppError{
		Code: "CORS_FORBIDDEN", Message: "The cross-origin request is not allowed.",
	})
}
