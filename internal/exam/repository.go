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
	StartExam(ctx context.Context, student_id, exam_id int64) (*ExamAttempt, bool, error)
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
	ErrExamNotPublished  = errors.New("exam is not published")
	ErrExamNotOpenedYet  = errors.New("exam has not opened yet")
	ErrNotEnrolled       = errors.New("student is not enrolled in this course")
	ErrExamAlreadySubmit = errors.New("exam attempt has already been submitted")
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

func (r *ExamRepository) StartExam(ctx context.Context, student_id, exam_id int64) (*ExamAttempt, bool, error) {
	// 1. Validate exam state and student enrollment
	check_query := `
		SELECT 
			e.is_published, 
			e.opens_at, 
			e.time_limit_seconds,
			(ce.student_id IS NOT NULL) AS is_enrolled FROM exams e
		LEFT JOIN course_enrollments ce ON ce.course_id = e.course_id AND ce.student_id = $2
		WHERE e.id = $1
	`
	var (
		is_published bool
		opens_at     time.Time
		is_enrolled  bool
		time_limit_seconds int
	)

	err := r.pool.QueryRow(ctx, check_query, exam_id, student_id).Scan(&is_published, &opens_at, &time_limit_seconds, &is_enrolled)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows){
			return nil, false, ErrExamNotFound
		}
		return nil, false, fmt.Errorf("failed to check exam eligibility: %w", err)
	}

	if !is_published {
		return nil, false, ErrExamNotPublished
	}

	if time.Now().Before(opens_at){
		return nil, false, ErrExamNotOpenedYet
	}

	if !is_enrolled {
		return nil, false, ErrNotEnrolled
	}

	// 2. Check the student already has an attempt for this exam
	existing_query := `SELECT id, exam_id, student_id, started_at, submitted_at, expires_at, status, score FROM exam_attempts WHERE exam_id = $1 AND student_id = $2 ORDER BY id DESC LIMIT 1`

	var attempt ExamAttempt
	err = r.pool.QueryRow(ctx, existing_query, exam_id, student_id).Scan(
		&attempt.ID,
		&attempt.ExamID,
		&attempt.StudentID,
		&attempt.StartedAt,
		&attempt.SubmittedAt,
		&attempt.ExpiresAt,
		&attempt.Status,
		&attempt.Score,
	)

	if err == nil {
		return &attempt, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, false, fmt.Errorf("failed to check existing attempt: %w", err)
	}

	// 3. Create new attempt
	insert_query := `
		INSERT INTO exam_attempts (exam_id, student_id, expires_at)
		VALUES ($1, $2, now() + make_interval(secs => $3))
		RETURNING id, exam_id, student_id, started_at, submitted_at, expires_at, status, score
	`
	err = r.pool.QueryRow(ctx, insert_query, exam_id, student_id, time_limit_seconds).Scan(
		&attempt.ID,
		&attempt.ExamID,
		&attempt.StudentID,
		&attempt.StartedAt,
		&attempt.SubmittedAt,
		&attempt.ExpiresAt,
		&attempt.Status,
		&attempt.Score,
	)

	if err != nil {
		// Handle race condition if two identical POST requests hit simultaneously
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			err = r.pool.QueryRow(ctx, existing_query, exam_id, student_id).Scan(
				&attempt.ID,
				&attempt.ExamID,
				&attempt.StudentID,
				&attempt.StartedAt,
				&attempt.SubmittedAt,
				&attempt.ExpiresAt,
				&attempt.Status,
				&attempt.Score,
			)
			if err == nil {
				return &attempt, false, nil
			}
		}
		return nil, false, fmt.Errorf("failed to create exam attempt: %w", err)
	}

	// true = newly created (201 Created)
	return &attempt, true, nil
}