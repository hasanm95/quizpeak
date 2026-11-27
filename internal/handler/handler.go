package handler

import (
	"github.com/go-chi/jwtauth"
	"github.com/hasanm95/quizpeak/internal/repository"
)

type Handler struct {
	tokenAuth *jwtauth.JWTAuth
	repo *repository.Repository
}

func NewHandler(repo *repository.Repository, tokenAuth *jwtauth.JWTAuth) *Handler {
	return &Handler{
		tokenAuth: tokenAuth,
		repo: repo,
	}
}