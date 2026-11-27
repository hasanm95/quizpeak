package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/hasanm95/quizpeak/internal/config"
)

func main(){
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
}