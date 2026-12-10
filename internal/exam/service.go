package exam

import (
	"context"
	"strings"
	"time"
)

type ExamService struct {
	repo ExamRepositoryInterface
}

type ExamServiceInterface interface {
	CreateExam(
		ctx context.Context,
		title string,
		description string,
		timeLimitSeconds int,
		opensAt time.Time,
		isPublished bool,
		createdBy int64,
		courseID int64,
	) (*Exam, error)
	AddQuestion(ctx context.Context, examID int64, title string, points int64, sortOrder int) (*Question, error)
	SetExamPublishStatus(ctx context.Context, examID int64, isPublished bool) (*Exam, error)
	AddOption(ctx context.Context, questionID int64, optionText string, isCorrect bool) (*Option, error)
	StartExam(ctx context.Context, studentID, examID int64) (*ExamAttempt, bool, error)
	SaveAnswer(ctx context.Context, studentID, attemptID, questionID, selectedOptionID int64) (*AttemptAnswer, error)
	GetActiveAttempt(ctx context.Context, attemptID, studentID int64) (*ActiveAttemptResponse, error)
	SubmitAttempt(ctx context.Context, studentID, attemptID int64) (*ExamAttempt, error)
	GetAttemptResult(ctx context.Context, attemptID, studentID int64) (*AttemptResultResponse, error)
	GetStudentAttempts(ctx context.Context, studentID int64) ([]StudentAttemptSummaryResponse, error)
	GetExamResultsForTeacher(ctx context.Context, examID, teacherID int64) (*TeacherExamResultsResponse, error)
}

func NewExamService(repo ExamRepositoryInterface) *ExamService {
	return &ExamService{
		repo: repo,
	}
}

func (s *ExamService) CreateExam(
	ctx context.Context,
	title string,
	description string,
	timeLimitSeconds int,
	opensAt time.Time,
	isPublished bool,
	createdBy int64,
	courseID int64,
) (*Exam, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)

	exam := &Exam{
		Title:            title,
		Description:      description,
		TimeLimitSeconds: timeLimitSeconds,
		OpensAt:          opensAt,
		IsPublished:      isPublished,
		CreatedBy:        createdBy,
		CourseID:         courseID,
	}

	err := s.repo.CreateExam(ctx, exam)

	return exam, err
}

func (s *ExamService) AddQuestion(ctx context.Context, examID int64, title string, points int64, sortOrder int) (*Question, error) {
	title = strings.TrimSpace(title)

	question := &Question{
		ExamID:    examID,
		Title:     title,
		Points:    points,
		SortOrder: sortOrder,
	}

	err := s.repo.AddQuestion(ctx, question)

	return question, err
}

func (s *ExamService) SetExamPublishStatus(ctx context.Context, examID int64, isPublished bool) (*Exam, error) {
	return s.repo.UpdateExamPublishStatus(ctx, examID, isPublished)
}

func (s *ExamService) AddOption(ctx context.Context, questionID int64, optionText string, isCorrect bool) (*Option, error) {
	option := &Option{
		QuestionID: questionID,
		OptionText: strings.TrimSpace(optionText),
		IsCorrect:  isCorrect,
	}

	if err := s.repo.AddOption(ctx, option); err != nil {
		return nil, err
	}

	return option, nil
}

func (s *ExamService) StartExam(ctx context.Context, studentID, examID int64) (*ExamAttempt, bool, error) {
	return s.repo.StartExam(ctx, studentID, examID)
}

func (s *ExamService) SaveAnswer(ctx context.Context, studentID, attemptID, questionID, selectedOptionID int64) (*AttemptAnswer, error) {
	return s.repo.SaveAnswer(ctx, studentID, attemptID, questionID, selectedOptionID)
}

func (s *ExamService) GetActiveAttempt(ctx context.Context, attemptID, studentID int64) (*ActiveAttemptResponse, error) {
	return s.repo.GetActiveAttempt(ctx, attemptID, studentID)
}

func (s *ExamService) SubmitAttempt(ctx context.Context, studentID, attemptID int64) (*ExamAttempt, error) {
	return s.repo.SubmitAttempt(ctx, studentID, attemptID)
}

func (s *ExamService) GetAttemptResult(ctx context.Context, attemptID, studentID int64) (*AttemptResultResponse, error) {
	return s.repo.GetAttemptResult(ctx, attemptID, studentID)
}

func (s *ExamService) GetStudentAttempts(ctx context.Context, studentID int64) ([]StudentAttemptSummaryResponse, error) {
	return s.repo.GetStudentAttempts(ctx, studentID)
}

func (s *ExamService) GetExamResultsForTeacher(ctx context.Context, examID, teacherID int64) (*TeacherExamResultsResponse, error) {
	return s.repo.GetExamResultsForTeacher(ctx, examID, teacherID)
}
