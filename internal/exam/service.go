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
		time_limit_seconds int,
		opens_at time.Time,
		is_published bool,
		created_by int64,
		course_id int64,
	) (*Exam, error)
	AddQuestion(ctx context.Context, exam_id int64, title string, points int64, sort_order int) (*Question, error)
	SetExamPublishStatus(ctx context.Context, exam_id int64, is_published bool) (*Exam, error)
	AddOption(ctx context.Context, question_id int64, option_text string, is_correct bool) (*Option, error)
	StartExam(ctx context.Context, student_id, exam_id int64) (*ExamAttempt, bool, error)
	SaveAnswer(ctx context.Context, student_id, attempt_id, question_id, selected_option_id int64) (*AttemptAnswer, error)
	GetActiveAttempt(ctx context.Context, student_id, attempt_id int64) (*ActiveAttemptResponse, error)
	SubmitAttempt(ctx context.Context, student_id, attempt_id int64) (*ExamAttempt, error)
	GetAttemptResult(ctx context.Context, student_id, attempt_id int64) (*AttemptResultResponse, error)
	GetStudentAttempts(ctx context.Context, studentID int64) ([]StudentAttemptSummary, error)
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
	time_limit_seconds int,
	opens_at time.Time,
	is_published bool,
	created_by int64,
	course_id int64,
) (*Exam, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)

	exam := &Exam{
		Title:            title,
		Description:      description,
		TimeLimitSeconds: time_limit_seconds,
		OpensAt:          opens_at,
		CreatedBy:        created_by,
		CourseID:         course_id,
	}

	err := s.repo.CreateExam(ctx, exam)

	return exam, err
}

func (s *ExamService) AddQuestion(ctx context.Context, exam_id int64, title string, points int64, sort_order int) (*Question, error) {
	title = strings.TrimSpace(title)

	question := &Question{
		ExamID:    exam_id,
		Title:     title,
		Points:    points,
		SortOrder: sort_order,
	}

	err := s.repo.AddQuestion(ctx, question)

	return question, err
}

func (s *ExamService) SetExamPublishStatus(ctx context.Context, exam_id int64, is_published bool) (*Exam, error) {
	return s.repo.UpdateExamPublishStatus(ctx, exam_id, is_published)
}

func (s *ExamService) AddOption(ctx context.Context, question_id int64, option_text string, is_correct bool) (*Option, error) {
	option := &Option{
		QuestionID: question_id,
		OptionText: strings.TrimSpace(option_text),
		IsCorrect:  is_correct,
	}

	if err := s.repo.AddOption(ctx, option); err != nil {
		return nil, err
	}

	return option, nil
}

func (s *ExamService) StartExam(ctx context.Context, student_id, exam_id int64) (*ExamAttempt, bool, error) {
	return s.repo.StartExam(ctx, student_id, exam_id)
}

func (s *ExamService) SaveAnswer(ctx context.Context, student_id, attempt_id, question_id, selected_option_id int64) (*AttemptAnswer, error) {
	return s.repo.SaveAnswer(ctx, student_id, attempt_id, question_id, selected_option_id)
}

func (s *ExamService) GetActiveAttempt(ctx context.Context, student_id, attempt_id int64) (*ActiveAttemptResponse, error) {
	return s.repo.GetActiveAttempt(ctx, student_id, attempt_id)
}

func (s *ExamService) SubmitAttempt(ctx context.Context, student_id, attempt_id int64) (*ExamAttempt, error) {
	return s.repo.SubmitAttempt(ctx, student_id, attempt_id)
}

func (s *ExamService) GetAttemptResult(ctx context.Context, attemptID, studentID int64) (*AttemptResultResponse, error) {
	return s.repo.GetAttemptResult(ctx, attemptID, studentID)
}

func (s *ExamService) GetStudentAttempts(ctx context.Context, studentID int64) ([]StudentAttemptSummary, error) {
	return s.repo.GetStudentAttempts(ctx, studentID)
}

func (s *ExamService) GetExamResultsForTeacher(ctx context.Context, examID, teacherID int64) (*TeacherExamResultsResponse, error) {
	return s.repo.GetExamResultsForTeacher(ctx, examID, teacherID)
}