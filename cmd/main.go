package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/go-chi/jwtauth/v5"
	"github.com/hasanm95/quizpeak/internal/auth"
	"github.com/hasanm95/quizpeak/internal/config"
	"github.com/hasanm95/quizpeak/internal/course"
	"github.com/hasanm95/quizpeak/internal/database"
	"github.com/hasanm95/quizpeak/internal/exam"
	"github.com/hasanm95/quizpeak/internal/handler"
	"github.com/hasanm95/quizpeak/internal/router"
)

var tokenAuth *jwtauth.JWTAuth

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	// Init Database
	pool, err := database.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	// Init toke auth
	tokenAuth = jwtauth.New("HS256", []byte(cfg.SecretKey), nil)

	// Auth
	authRepo := auth.NewAuthRepository(pool)
	authSvc := auth.NewAuthService(authRepo, tokenAuth)
	authHandler := auth.NewAuthHandler(authSvc)

	// Course
	courseRepo := course.NewCourseRepository(pool)
	courseSvc := course.NewCourseService(courseRepo)
	courseHandler := course.NewCourseHandler(courseSvc)

	// Exam
	examRepo := exam.NewExamRepository(pool)
	examSvc := exam.NewExamService(examRepo)
	examHandler := exam.NewExamHandler(examSvc)

	h := &handler.Handlers{
		Auth:   authHandler,
		Course: courseHandler,
		Exam:   examHandler,
	}

	r := router.NewRouter(h, tokenAuth)

	http.ListenAndServe(":"+cfg.Port, r)
}
