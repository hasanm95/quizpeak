package service

import (
	"context"

	"github.com/go-chi/jwtauth/v5"
	"github.com/hasanm95/quizpeak/internal/model"
	"github.com/hasanm95/quizpeak/internal/repository"
)

type Service struct {
	repo      repository.RepositoryInterface
	tokenAuth *jwtauth.JWTAuth
}

type ServiceInterface interface {
	Signup(ctx context.Context, email, password string) (*model.User, error)
	Login(ctx context.Context, email, password string) (string, error)
	CreateCourse(ctx context.Context, title string) (*model.Course, error)
}

func NewService(repo repository.RepositoryInterface, tokenAuth *jwtauth.JWTAuth) *Service {
	return &Service{
		repo:      repo,
		tokenAuth: tokenAuth,
	}
}