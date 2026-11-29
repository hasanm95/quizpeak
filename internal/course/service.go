package course

import (
	"context"
	"strings"
)

type CourseService struct {
	repo      CourseRepositoryInterface
}

type CourseServiceInterface interface {
	CreateCourse(ctx context.Context, title string) (*Course, error)
}

func NewCourseService(repo CourseRepositoryInterface) *CourseService {
	return &CourseService{
		repo:      repo,
	}
}

func (s *CourseService) CreateCourse(ctx context.Context, title string) (*Course, error) {
	title = strings.TrimSpace(title)

	course := &Course{
		Title:        title,
	}

	err := s.repo.CreateCourse(ctx, course)

	return course, err
}