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
	CreateModule(ctx context.Context, courseId int, title string, sort_order int) (*Module, error)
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

func (s *CourseService) CreateModule(ctx context.Context, courseId int, title string, sort_order int) (*Module, error) {
	title = strings.TrimSpace(title)

	module := &Module{
		Title: title,
		CourseID: courseId,
		SortOrder: sort_order,
	}

	err := s.repo.CreateModule(ctx, module)

	return module, err
}