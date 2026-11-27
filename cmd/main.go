package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/hasanm95/quizpeak/internal/config"
	"github.com/hasanm95/quizpeak/internal/database"
	"github.com/hasanm95/quizpeak/internal/handler"
	"github.com/hasanm95/quizpeak/internal/repository"
	"github.com/hasanm95/quizpeak/internal/router"
)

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

	// Init router
	r := router.New()

	// Init handler
	_ = handler.NewHandler(cfg.SecretKey)

	// Init Repository
	repository.NewRepository(pool)

	http.ListenAndServe(":"+cfg.Port, r)
}