package course

import (
	"context"
	"strings"
)

type CourseService struct {
	repo CourseRepositoryInterface
}

type CourseServiceInterface interface {
	CreateCourse(ctx context.Context, title string) (*Course, error)
	CreateModule(ctx context.Context, course_id int, title string, sort_order int) (*Module, error)
	CreateLesson(ctx context.Context, title string, length int, video_url string, content string, module_Id int, sort_order int) (*Lesson, error)
	GetEnrolledCourses(ctx context.Context, student_id int64) ([]Course, error)
	GetCourseWithProgress(ctx context.Context, course_id int64, student_id int64) (*CourseDetailResponse, error)
	UpdateLessonProgress(ctx context.Context, user_id, lesson_id int64, last_seen int, is_completed bool) (*LessonProgress, error)
}

func NewCourseService(repo CourseRepositoryInterface) *CourseService {
	return &CourseService{
		repo: repo,
	}
}

func (s *CourseService) CreateCourse(ctx context.Context, title string) (*Course, error) {
	title = strings.TrimSpace(title)

	course := &Course{
		Title: title,
	}

	err := s.repo.CreateCourse(ctx, course)

	return course, err
}

func (s *CourseService) CreateModule(ctx context.Context, course_id int, title string, sort_order int) (*Module, error) {
	// Check if module exist
	_, err := s.repo.GetCourseByID(ctx, course_id)
	if err != nil {
		return nil, err
	}

	title = strings.TrimSpace(title)

	module := &Module{
		Title:     title,
		CourseID:  course_id,
		SortOrder: sort_order,
	}

	err = s.repo.CreateModule(ctx, module)

	return module, err
}

func (s *CourseService) CreateLesson(ctx context.Context, title string, length int, video_url string, content string, module_Id int, sort_order int) (*Lesson, error) {
	// Check if module exist
	_, err := s.repo.GetModuleByID(ctx, module_Id)
	if err != nil {
		return nil, err
	}

	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)

	lesson := &Lesson{
		Title:     title,
		Length:    length,
		VideoURL:  video_url,
		Content:   content,
		ModuleID:  module_Id,
		SortOrder: sort_order,
	}

	err = s.repo.CreateLesson(ctx, lesson)

	return lesson, err
}

func (s *CourseService) GetEnrolledCourses(ctx context.Context, student_id int64) ([]Course, error) {
	return s.repo.GetEnrolledCourses(ctx, student_id)
}

func (s *CourseService) GetCourseWithProgress(ctx context.Context, course_id, student_id int64) (*CourseDetailResponse, error) {
	return s.repo.GetCourseWithProgress(ctx, course_id, student_id)
}

func (s *CourseService) UpdateLessonProgress(ctx context.Context, user_id, lesson_id int64, last_seen int, is_completed bool) (*LessonProgress, error) {
	return s.repo.UpsertLessonProgress(ctx, user_id, lesson_id, last_seen, is_completed)
}
