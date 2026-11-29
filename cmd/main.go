package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/go-chi/jwtauth/v5"
	"github.com/hasanm95/quizpeak/internal/config"
	"github.com/hasanm95/quizpeak/internal/database"
	"github.com/hasanm95/quizpeak/internal/handler"
	"github.com/hasanm95/quizpeak/internal/repository"
	"github.com/hasanm95/quizpeak/internal/router"
	"github.com/hasanm95/quizpeak/internal/service"
)

var tokenAuth *jwtauth.JWTAuth

func main(){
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

	// Init Repository
	repo := repository.NewRepository(pool)

	// Init Service
	svc := service.NewService(repo, tokenAuth)

	// Init handler
	h := handler.NewHandler(svc)

	// Init router
	r := router.NewRouter(h, tokenAuth)


	http.ListenAndServe(":"+cfg.Port, r)
}