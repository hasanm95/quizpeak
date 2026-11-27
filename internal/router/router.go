package router

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/jwtauth"
	"github.com/hasanm95/quizpeak/internal/handler"
)


func NewRouter(h *handler.Handler, tokenAuth *jwtauth.JWTAuth)*chi.Mux{
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Timeout(60 * time.Second))

	// Public Routes
	r.Group(func(r chi.Router) {
		// Health Check
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(200)
			w.Write([]byte("OK"))
		})

		// Auth
		r.Post("/signup", h.SignupHandler)
		r.Post("/login", h.LoginHandler)
	})

	return r
}