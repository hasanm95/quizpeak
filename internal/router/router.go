package router

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/jwtauth/v5"
	"github.com/hasanm95/quizpeak/internal/auth"
	"github.com/hasanm95/quizpeak/internal/course"
	"github.com/hasanm95/quizpeak/internal/exam"
	custommiddleware "github.com/hasanm95/quizpeak/internal/middleware"
)

type Handlers struct {
	Auth   *auth.AuthHandler
	Course *course.CourseHandler
	Exam   *exam.ExamHandler
}

func NewRouter(h *Handlers, tokenAuth *jwtauth.JWTAuth) *chi.Mux {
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
		r.Post("/signup", h.Auth.Signup)
		r.Post("/login", h.Auth.Login)
	})

	// Authenticated Routes
	r.Group(func(r chi.Router) {
		r.Use(jwtauth.Verifier(tokenAuth))
		r.Use(jwtauth.Authenticator(tokenAuth))

		// Student Routes
		r.Group(func(r chi.Router) {
			r.Use(custommiddleware.RequireRoles("student"))
			r.Get("/courses", h.Course.GetEnrolledCourses)
			r.Get("/courses/{id}", h.Course.GetCourseDetail)
			r.Put("/lessons/{id}/progress", h.Course.UpdateLessonProgress)
			r.Post("/exams/{id}/start", h.Exam.StartExam)
			r.Put("/attempts/{id}/answers/{questionId}", h.Exam.SaveAnswer)
			r.Get("/attempts/{id}", h.Exam.GetActiveAttempt)
			r.Post("/attempts/{id}/submit", h.Exam.SubmitAttempt)
			r.Get("/attempts/{id}/result", h.Exam.GetAttemptResult)
		})

		// Teacher Routes
		r.Group(func(r chi.Router) {
			r.Use(custommiddleware.RequireRoles("teacher"))
			r.Post("/courses", h.Course.CreateCourse)
			r.Post("/courses/{id}/enrollments", h.Course.EnrollStudent)
			r.Post("/courses/{id}/modules", h.Course.CreateModule)
			r.Post("/modules/{id}/lessons", h.Course.CreateLesson)
			r.Post("/exams", h.Exam.CreateExam)
			r.Patch("/exams/{id}", h.Exam.UpdateExamPublishStatus)
			r.Post("/exams/{id}/questions", h.Exam.AddQuestion)
			r.Post("/questions/{id}/options", h.Exam.AddOption)
			r.Get("/exams/{id}/results", h.Exam.GetExamResults)
		})
	})

	return r
}
