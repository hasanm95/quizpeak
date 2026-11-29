package service

import (
	"context"
	"strings"

	"github.com/hasanm95/quizpeak/internal/model"
)

func (s *Service) CreateCourse(ctx context.Context, title string) (*model.Course, error) {
	title = strings.TrimSpace(title)

	course := &model.Course{
		Title:        title,
	}

	err := s.repo.CreateCourse(ctx, course)

	return course, err
}