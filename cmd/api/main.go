package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/jwtauth/v5"
	"github.com/hasanm95/quizpeak/internal/auth"
	"github.com/hasanm95/quizpeak/internal/config"
	"github.com/hasanm95/quizpeak/internal/course"
	"github.com/hasanm95/quizpeak/internal/database"
	"github.com/hasanm95/quizpeak/internal/exam"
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
	defer pool.Close()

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

	h := &router.Handlers{
		Auth:   authHandler,
		Course: courseHandler,
		Exam:   examHandler,
	}

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router.NewRouter(h, tokenAuth),
	}

	go func() {
		log.Printf("listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
