package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		writer := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		next.ServeHTTP(writer, r)

		route := chi.RouteContext(r.Context()).RoutePattern()

		if route == "" {
			route = "unmatched"
		}

		status := writer.Status()

		if status == 0 {
			status = http.StatusOK
		}

		log.Printf(
			"method=%q route=%q status=%d duration=%q",
			r.Method,
			route,
			status,
			time.Since(start),
		)
	})
}
