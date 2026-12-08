package exam

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ExamRepository struct {
	pool *pgxpool.Pool
}

type ExamRepositoryInterface interface {
	CreateExam(ctx context.Context, exam *Exam) error
	AddQuestion(ctx context.Context, question *Question) error
	UpdateExamPublishStatus(ctx context.Context, exam_id int64, is_published bool) (*Exam, error)
	AddOption(ctx context.Context, option *Option) error
}

func NewExamRepository(pool *pgxpool.Pool) *ExamRepository {
	return &ExamRepository{
		pool: pool,
	}
}

var (
	ErrCourseNotFound   = errors.New("course not found")
	ErrExamNotFound     = errors.New("exam not found")
	ErrQuestionNotFound = errors.New("question not found")
)

func (r *ExamRepository) CreateExam(ctx context.Context, exam *Exam) error {
	query := `INSERT INTO exams(title, description, time_limit_seconds, opens_at, is_published, created_by, created_at, course_id) VALUES($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id, created_at`

	err := r.pool.QueryRow(ctx, query, exam.Title, exam.Description, exam.TimeLimitSeconds, exam.OpensAt, exam.IsPublished, exam.CreatedBy, time.Now(), exam.CourseID).Scan(&exam.ID, &exam.CreatedAt)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return ErrCourseNotFound
	}
	return err
}

func (r *ExamRepository) AddQuestion(ctx context.Context, question *Question) error {
	query := `INSERT INTO questions(exam_id, title, points, sort_order) VALUES($1, $2, $3, $4) RETURNING id`

	err := r.pool.QueryRow(ctx, query, question.ExamID, question.Title, question.Points, question.SortOrder).Scan(&question.ID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return ErrExamNotFound
	}

	return err
}

func (r *ExamRepository) UpdateExamPublishStatus(ctx context.Context, exam_id int64, is_published bool) (*Exam, error) {
	query := `UPDATE exams SET is_published = $1 WHERE id = $2 RETURNING id, title, description, time_limit_seconds, opens_at, is_published, created_by, created_at, course_id`

	var e Exam
	err := r.pool.QueryRow(ctx, query, is_published, exam_id).Scan(
		&e.ID,
		&e.Title,
		&e.Description,
		&e.TimeLimitSeconds,
		&e.OpensAt,
		&e.IsPublished,
		&e.CreatedBy,
		&e.CreatedAt,
		&e.CourseID,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrExamNotFound
		}
		return nil, fmt.Errorf("failed to update exam publish status: %w", err)
	}

	return &e, nil
}

func (r *ExamRepository) AddOption(ctx context.Context, option *Option) error {
	query := `
		INSERT INTO options (question_id, option_text, is_correct)
		VALUES ($1, $2, $3)
		RETURNING id
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		option.QuestionID,
		option.OptionText,
		option.IsCorrect,
	).Scan(&option.ID)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrQuestionNotFound
		}
		return fmt.Errorf("failed to add option: %w", err)
	}

	return nil
}
