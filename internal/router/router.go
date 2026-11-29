package router

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/jwtauth/v5"
	"github.com/hasanm95/quizpeak/internal/handler"
	custommiddleware "github.com/hasanm95/quizpeak/internal/middleware"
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
		r.Post("/signup", h.Signup)
		r.Post("/login", h.Login)
	})

	// Authenticated Routes
	r.Group(func(r chi.Router) {
		r.Use(jwtauth.Verifier(tokenAuth))
		r.Use(jwtauth.Authenticator(tokenAuth))

		// Student Routes
		r.Group(func(r chi.Router) {
			r.Use(custommiddleware.RequireRoles(("student")))
			r.Get("/courses", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(200)
				w.Write([]byte("List of courses"))
			})
		})

		// Teacher Routes
		r.Group(func(r chi.Router) {
			r.Use(custommiddleware.RequireRoles(("teacher")))
			r.Post("/courses", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(201)
				w.Write([]byte("Create course"))
			})
		})
	})

	return r
}