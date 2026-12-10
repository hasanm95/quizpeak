package course

import (
	"context"
	"strings"
)

type CourseService struct {
	repo CourseRepositoryInterface
}

type CourseServiceInterface interface {
	CreateCourse(ctx context.Context, title string, createdBy int64) (*Course, error)
	CreateModule(ctx context.Context, courseID int64, title string, sortOrder int) (*Module, error)
	CreateLesson(ctx context.Context, title string, length int, videoURL string, content string, moduleID int64, sortOrder int) (*Lesson, error)
	EnrollStudent(ctx context.Context, teacherID, courseID int64, email string) (*Enrollment, error)
	GetEnrolledCourses(ctx context.Context, studentID int64) ([]Course, error)
	GetCourseWithProgress(ctx context.Context, courseID, studentID int64) (*CourseDetailResponse, error)
	UpdateLessonProgress(ctx context.Context, userID, lessonID int64, lastSeen int, isCompleted bool) (*LessonProgress, error)
}

func NewCourseService(repo CourseRepositoryInterface) *CourseService {
	return &CourseService{
		repo: repo,
	}
}

func (s *CourseService) CreateCourse(ctx context.Context, title string, createdBy int64) (*Course, error) {
	title = strings.TrimSpace(title)

	course := &Course{
		Title:     title,
		CreatedBy: &createdBy,
	}

	err := s.repo.CreateCourse(ctx, course)

	return course, err
}

func (s *CourseService) CreateModule(ctx context.Context, courseID int64, title string, sortOrder int) (*Module, error) {
	// Check if module exist
	_, err := s.repo.GetCourseByID(ctx, courseID)
	if err != nil {
		return nil, err
	}

	title = strings.TrimSpace(title)

	module := &Module{
		Title:     title,
		CourseID:  courseID,
		SortOrder: sortOrder,
	}

	err = s.repo.CreateModule(ctx, module)

	return module, err
}

func (s *CourseService) CreateLesson(ctx context.Context, title string, length int, videoURL string, content string, moduleID int64, sortOrder int) (*Lesson, error) {
	// Check if module exist
	_, err := s.repo.GetModuleByID(ctx, moduleID)
	if err != nil {
		return nil, err
	}

	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)

	lesson := &Lesson{
		Title:     title,
		Length:    length,
		VideoURL:  videoURL,
		Content:   content,
		ModuleID:  moduleID,
		SortOrder: sortOrder,
	}

	err = s.repo.CreateLesson(ctx, lesson)

	return lesson, err
}

func (s *CourseService) GetEnrolledCourses(ctx context.Context, studentID int64) ([]Course, error) {
	return s.repo.GetEnrolledCourses(ctx, studentID)
}

func (s *CourseService) GetCourseWithProgress(ctx context.Context, courseID, studentID int64) (*CourseDetailResponse, error) {
	return s.repo.GetCourseWithProgress(ctx, courseID, studentID)
}

func (s *CourseService) UpdateLessonProgress(ctx context.Context, userID, lessonID int64, lastSeen int, isCompleted bool) (*LessonProgress, error) {
	return s.repo.UpsertLessonProgress(ctx, userID, lessonID, lastSeen, isCompleted)
}

func (s *CourseService) EnrollStudent(ctx context.Context, teacherID, courseID int64, email string) (*Enrollment, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	return s.repo.EnrollStudent(ctx, teacherID, courseID, email)
}
