package exam

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type DBPool interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

type ExamRepository struct {
	pool DBPool
}

type ExamRepositoryInterface interface {
	CreateExam(ctx context.Context, exam *Exam) error
	AddQuestion(ctx context.Context, question *Question) error
	UpdateExamPublishStatus(ctx context.Context, examID int64, isPublished bool) (*Exam, error)
	AddOption(ctx context.Context, option *Option) error
	StartExam(ctx context.Context, studentID, examID int64) (*ExamAttempt, bool, error)
	SaveAnswer(ctx context.Context, studentID, attemptID, questionID, selectedOptionID int64) (*AttemptAnswer, error)
	GetActiveAttempt(ctx context.Context, attemptID, studentID int64) (*ActiveAttemptResponse, error)
	SubmitAttempt(ctx context.Context, studentID, attemptID int64) (*ExamAttempt, error)
	GetAttemptResult(ctx context.Context, attemptID, studentID int64) (*AttemptResultResponse, error)
	GetStudentAttempts(ctx context.Context, studentID int64) ([]StudentAttemptSummaryResponse, error)
	GetExamResultsForTeacher(ctx context.Context, examID, teacherID int64) (*TeacherExamResultsResponse, error)
}

func NewExamRepository(pool DBPool) *ExamRepository {
	return &ExamRepository{
		pool: pool,
	}
}

var (
	ErrCourseNotFound       = errors.New("course not found")
	ErrExamNotFound         = errors.New("exam not found")
	ErrQuestionNotFound     = errors.New("question not found")
	ErrExamNotPublished     = errors.New("exam is not published")
	ErrExamNotOpenedYet     = errors.New("exam has not opened yet")
	ErrNotEnrolled          = errors.New("student is not enrolled in this course")
	ErrExamAlreadySubmit    = errors.New("exam attempt has already been submitted")
	ErrAttemptNotFound      = errors.New("attempt not found")
	ErrExamIsExpired        = errors.New("exam is expired")
	ErrForbiddenAttempt     = errors.New("attempt does not belong to this student")
	ErrAttemptAlreadyClosed = errors.New("attempt is already submitted or expired")
	ErrInvalidQuestionOrOpt = errors.New("invalid question or option does not belong to this question")
	ErrAttemptNotSubmitted  = errors.New("attempt has not been submitted yet")
	ErrNotCourseOwner       = errors.New("only the teacher who owns this course can view results")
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
	query := `INSERT INTO questions(exam_id, title, points, sort_order) VALUES($1, $2, $3, $4) RETURNING id, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query, question.ExamID, question.Title, question.Points, question.SortOrder).Scan(&question.ID, &question.CreatedAt, &question.UpdatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return ErrExamNotFound
	}

	return err
}

func (r *ExamRepository) UpdateExamPublishStatus(ctx context.Context, examID int64, isPublished bool) (*Exam, error) {
	query := `UPDATE exams SET is_published = $1 WHERE id = $2 RETURNING id, title, description, time_limit_seconds, opens_at, is_published, created_by, created_at, course_id`

	var exam Exam
	err := r.pool.QueryRow(ctx, query, isPublished, examID).Scan(
		&exam.ID,
		&exam.Title,
		&exam.Description,
		&exam.TimeLimitSeconds,
		&exam.OpensAt,
		&exam.IsPublished,
		&exam.CreatedBy,
		&exam.CreatedAt,
		&exam.CourseID,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrExamNotFound
		}
		return nil, fmt.Errorf("failed to update exam publish status: %w", err)
	}

	return &exam, nil
}

func (r *ExamRepository) AddOption(ctx context.Context, option *Option) error {
	query := `
		INSERT INTO options (question_id, option_text, is_correct)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		option.QuestionID,
		option.OptionText,
		option.IsCorrect,
	).Scan(&option.ID, &option.CreatedAt, &option.UpdatedAt)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrQuestionNotFound
		}
		return fmt.Errorf("failed to add option: %w", err)
	}

	return nil
}

func (r *ExamRepository) StartExam(ctx context.Context, studentID, examID int64) (*ExamAttempt, bool, error) {
	// 1. Validate exam state and student enrollment
	checkQuery := `
		SELECT 
			e.is_published, 
			e.opens_at, 
			e.time_limit_seconds,
			(ce.student_id IS NOT NULL) AS is_enrolled FROM exams e
		LEFT JOIN course_enrollments ce ON ce.course_id = e.course_id AND ce.student_id = $2
		WHERE e.id = $1
	`
	var (
		isPublished      bool
		opensAt          time.Time
		isEnrolled       bool
		timeLimitSeconds int
	)

	err := r.pool.QueryRow(ctx, checkQuery, examID, studentID).Scan(&isPublished, &opensAt, &timeLimitSeconds, &isEnrolled)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, false, ErrExamNotFound
		}
		return nil, false, fmt.Errorf("failed to check exam eligibility: %w", err)
	}

	if !isPublished {
		return nil, false, ErrExamNotPublished
	}

	if time.Now().Before(opensAt) {
		return nil, false, ErrExamNotOpenedYet
	}

	if !isEnrolled {
		return nil, false, ErrNotEnrolled
	}

	// 2. Check the student already has an attempt for this exam
	existingQuery := `SELECT id, exam_id, student_id, started_at, submitted_at, expires_at, status, score FROM exam_attempts WHERE exam_id = $1 AND student_id = $2 ORDER BY id DESC LIMIT 1`

	var attempt ExamAttempt
	err = r.pool.QueryRow(ctx, existingQuery, examID, studentID).Scan(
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
	insertQuery := `
		INSERT INTO exam_attempts (exam_id, student_id, expires_at)
		VALUES ($1, $2, now() + make_interval(secs => $3))
		RETURNING id, exam_id, student_id, started_at, submitted_at, expires_at, status, score
	`
	err = r.pool.QueryRow(ctx, insertQuery, examID, studentID, timeLimitSeconds).Scan(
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
			err = r.pool.QueryRow(ctx, existingQuery, examID, studentID).Scan(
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

func (r *ExamRepository) SaveAnswer(ctx context.Context, studentID, attemptID, questionID, selectedOptionID int64) (*AttemptAnswer, error) {
	// 1. Verify attempt ownership, status, expiration, AND that the question belongs to this exam
	checkQuery := `
		SELECT
			ea.student_id,
			ea.status,
			ea.expires_at,
			(q.id IS NOT NULL) AS question_belongs_to_exam
		FROM exam_attempts ea
		LEFT JOIN questions q ON q.id = $2 AND q.exam_id = ea.exam_id
		WHERE ea.id = $1
	`

	var (
		ownerID               int64
		status                string
		expiresAt             time.Time
		questionBelongsToExam bool
	)

	err := r.pool.QueryRow(ctx, checkQuery, attemptID, questionID).Scan(&ownerID, &status, &expiresAt, &questionBelongsToExam)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAttemptNotFound
		}
		return nil, fmt.Errorf("failed to check attempt: %w", err)
	}

	if ownerID != studentID {
		return nil, ErrForbiddenAttempt
	}

	if status != "in_progress" || time.Now().After(expiresAt) {
		return nil, ErrAttemptAlreadyClosed
	}

	if !questionBelongsToExam {
		return nil, ErrInvalidQuestionOrOpt
	}

	// 2. Upsert the answer
	upsertQuery := `
		INSERT INTO attempt_answers (attempt_id, question_id, selected_option_id, updated_at) VALUES ($1, $2, $3, $4)
		ON CONFLICT (attempt_id, question_id)
		DO UPDATE SET selected_option_id = EXCLUDED.selected_option_id
		RETURNING attempt_id, question_id, selected_option_id
	`

	var saved AttemptAnswer
	err = r.pool.QueryRow(ctx, upsertQuery, attemptID, questionID, selectedOptionID, time.Now()).Scan(
		&saved.AttemptID,
		&saved.QuestionID,
		&saved.OptionID,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			// Composite foreign key rejected (option_id, question_id) mismatch
			return nil, ErrInvalidQuestionOrOpt
		}
		return nil, fmt.Errorf("failed to save attempt answer: %w", err)
	}

	return &saved, nil
}

func (r *ExamRepository) GetActiveAttempt(ctx context.Context, attemptID, studentID int64) (*ActiveAttemptResponse, error) {
	query := `
		SELECT 
			ea.id,
			ea.exam_id,
			ea.student_id,
			ea.started_at,
			ea.expires_at,
			ea.status,
			q.id,
			q.title,
			q.points,
			q.sort_order,
			o.id,
			o.option_text,
			aa.selected_option_id
		FROM exam_attempts ea
		LEFT JOIN questions q ON q.exam_id = ea.exam_id
		LEFT JOIN options o ON o.question_id = q.id
		LEFT JOIN attempt_answers aa ON aa.attempt_id = ea.id AND aa.question_id = q.id
		WHERE ea.id = $1
		ORDER BY q.sort_order ASC, q.id ASC, o.id ASC
	`

	rows, err := r.pool.Query(ctx, query, attemptID)
	if err != nil {
		return nil, fmt.Errorf("failed to query active attempt: %w", err)
	}
	defer rows.Close()

	var (
		res           *ActiveAttemptResponse
		questionIndex = make(map[int64]int)
		seenOptions   = make(map[int64]bool)
		foundAnyRow   bool
	)

	for rows.Next() {
		foundAnyRow = true

		var (
			attID            int64
			examID           int64
			ownerID          int64
			startedAt        time.Time
			expiresAt        time.Time
			status           string
			questionID       *int64
			questionTitle    *string
			questionPoints   *int64
			questionOrder    *int
			optionID         *int64
			optionText       *string
			selectedOptionID *int64
		)

		if err := rows.Scan(
			&attID,
			&examID,
			&ownerID,
			&startedAt,
			&expiresAt,
			&status,
			&questionID,
			&questionTitle,
			&questionPoints,
			&questionOrder,
			&optionID,
			&optionText,
			&selectedOptionID,
		); err != nil {
			return nil, fmt.Errorf("failed to scan attempt row: %w", err)
		}

		// Initialize the top-level response on the first row and verify ownership/state
		if res == nil {
			if ownerID != studentID {
				return nil, ErrForbiddenAttempt
			}
			if status != "in_progress" || time.Now().After(expiresAt) {
				return nil, ErrAttemptAlreadyClosed
			}

			secondsLeft := int(time.Until(expiresAt).Seconds())
			if secondsLeft < 0 {
				secondsLeft = 0
			}

			res = &ActiveAttemptResponse{
				AttemptID:   attID,
				ExamID:      examID,
				StartedAt:   startedAt,
				ExpiresAt:   expiresAt,
				SecondsLeft: secondsLeft,
				Status:      status,
				Questions:   make([]AttemptQuestionResponse, 0),
			}
		}

		// Group questions and options
		if questionID != nil {
			qIdx, exists := questionIndex[*questionID]
			if !exists {
				res.Questions = append(res.Questions, AttemptQuestionResponse{
					ID:               *questionID,
					Title:            *questionTitle,
					Points:           *questionPoints,
					SortOrder:        *questionOrder,
					SelectedOptionID: selectedOptionID,
					Options:          make([]AttemptOptionResponse, 0),
				})
				qIdx = len(res.Questions) - 1
				questionIndex[*questionID] = qIdx
			}

			if optionID != nil && !seenOptions[*optionID] {
				seenOptions[*optionID] = true
				res.Questions[qIdx].Options = append(res.Questions[qIdx].Options, AttemptOptionResponse{
					ID:         *optionID,
					OptionText: *optionText,
				})
			}
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating attempt rows: %w", err)
	}

	if !foundAnyRow {
		return nil, ErrAttemptNotFound
	}

	return res, nil
}

func (r *ExamRepository) SubmitAttempt(ctx context.Context, studentID, attemptID int64) (*ExamAttempt, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Lock the attempt row and verify ownership & status
	attemptQuery := `
		SELECT 
			exam_id,
			student_id,
			started_at,
			expires_at,
			submitted_at,
			status,
			score
		FROM exam_attempts
		WHERE id = $1
		FOR UPDATE
	`

	existing := ExamAttempt{
		ID: attemptID,
	}

	err = tx.QueryRow(ctx, attemptQuery, attemptID).Scan(
		&existing.ExamID,
		&existing.StudentID,
		&existing.StartedAt,
		&existing.ExpiresAt,
		&existing.SubmittedAt,
		&existing.Status,
		&existing.Score,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAttemptNotFound
		}
		return nil, fmt.Errorf("failed to check attempt: %w", err)
	}

	if existing.StudentID != studentID {
		return nil, ErrForbiddenAttempt
	}

	if existing.Status == "submitted" {
		return &existing, nil
	}

	if existing.Status != "in_progress" {
		return nil, ErrAttemptAlreadyClosed
	}

	// 2. Calculate total score across all questions in this exam for this attempt
	scoreQuery := `
		SELECT COALESCE(SUM(q.points), 0)
		FROM questions q
		INNER JOIN attempt_answers aa 
			ON aa.question_id = q.id 
			AND aa.attempt_id = $1
		INNER JOIN options o 
			ON o.id = aa.selected_option_id 
			AND o.is_correct = true
		WHERE q.exam_id = $2
	`

	var score int
	if err := tx.QueryRow(ctx, scoreQuery, attemptID, existing.ExamID).Scan(&score); err != nil {
		return nil, fmt.Errorf("failed to calculate score: %w", err)
	}

	finalStatus := "submitted"
	if time.Now().After(existing.ExpiresAt) {
		finalStatus = "expired"
	}


	// 3. Mark attempt as submitted and save the score
	submitQuery := `
		UPDATE exam_attempts
		SET submitted_at = now(), status = $1, score = $2
		WHERE id = $3
		RETURNING id, exam_id, student_id, started_at, expires_at, submitted_at, status, score
	`

	var updated ExamAttempt
	err = tx.QueryRow(ctx, submitQuery, finalStatus, score, attemptID).Scan(
		&updated.ID,
		&updated.ExamID,
		&updated.StudentID,
		&updated.StartedAt,
		&updated.ExpiresAt,
		&updated.SubmittedAt,
		&updated.Status,
		&updated.Score,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update submitted attempt: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return &updated, nil
}

func (r *ExamRepository) GetAttemptResult(ctx context.Context, attemptID, studentID int64) (*AttemptResultResponse, error) {
	query := `
		SELECT 
			ea.id,
			ea.exam_id,
			e.title,
			ea.student_id,
			ea.started_at,
			ea.submitted_at,
			ea.status,
			ea.score,
			q.id,
			q.title,
			q.points,
			q.sort_order,
			o.id,
			o.option_text,
			o.is_correct,
			aa.selected_option_id
		FROM exam_attempts ea
		INNER JOIN exams e ON e.id = ea.exam_id
		LEFT JOIN questions q ON q.exam_id = ea.exam_id
		LEFT JOIN options o ON o.question_id = q.id
		LEFT JOIN attempt_answers aa ON aa.attempt_id = ea.id AND aa.question_id = q.id
		WHERE ea.id = $1
		ORDER BY q.sort_order ASC, q.id ASC, o.id ASC
	`

	rows, err := r.pool.Query(ctx, query, attemptID)
	if err != nil {
		return nil, fmt.Errorf("failed to query attempt result: %w", err)
	}
	defer rows.Close()

	var (
		res           *AttemptResultResponse
		questionIndex = make(map[int64]int)
		seenOptions   = make(map[int64]bool)
		foundAnyRow   bool
	)

	for rows.Next() {
		foundAnyRow = true

		var (
			attID            int64
			examID           int64
			examTitle        string
			ownerID          int64
			startedAt        time.Time
			submittedAt      *time.Time
			status           string
			score            *int
			questionID       *int64
			questionTitle    *string
			questionPoints   *int64
			questionOrder    *int
			optionID         *int64
			optionText       *string
			optionIsCorrect  *bool
			selectedOptionID *int64
		)

		if err := rows.Scan(
			&attID,
			&examID,
			&examTitle,
			&ownerID,
			&startedAt,
			&submittedAt,
			&status,
			&score,
			&questionID,
			&questionTitle,
			&questionPoints,
			&questionOrder,
			&optionID,
			&optionText,
			&optionIsCorrect,
			&selectedOptionID,
		); err != nil {
			return nil, fmt.Errorf("failed to scan attempt result row: %w", err)
		}

		// Verify ownership and submitted status on the first row
		if res == nil {
			if ownerID != studentID {
				return nil, ErrForbiddenAttempt
			}
			if (status != "submitted" && status != "expired") || submittedAt == nil || score == nil {
				return nil, ErrAttemptNotSubmitted
			}

			res = &AttemptResultResponse{
				AttemptID:   attID,
				ExamID:      examID,
				ExamTitle:   examTitle,
				StartedAt:   startedAt,
				SubmittedAt: *submittedAt,
				Score:       *score,
				Questions:   make([]ResultQuestionResponse, 0),
			}
		}

		if questionID != nil {
			qIdx, exists := questionIndex[*questionID]
			if !exists {
				res.TotalPoints += *questionPoints
				res.Questions = append(res.Questions, ResultQuestionResponse{
					ID:               *questionID,
					Title:            *questionTitle,
					Points:           *questionPoints,
					SortOrder:        *questionOrder,
					SelectedOptionID: selectedOptionID,
					EarnedPoints:     0,
					Options:          make([]ResultOptionResponse, 0),
				})
				qIdx = len(res.Questions) - 1
				questionIndex[*questionID] = qIdx
			}

			if optionID != nil && !seenOptions[*optionID] {
				seenOptions[*optionID] = true
				res.Questions[qIdx].Options = append(res.Questions[qIdx].Options, ResultOptionResponse{
					ID:         *optionID,
					OptionText: *optionText,
					IsCorrect:  *optionIsCorrect,
				})

				// Award question points if this option was selected and is correct
				if selectedOptionID != nil && *selectedOptionID == *optionID && *optionIsCorrect {
					res.Questions[qIdx].EarnedPoints = *questionPoints
				}
			}
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating attempt result rows: %w", err)
	}

	if !foundAnyRow {
		return nil, ErrAttemptNotFound
	}

	return res, nil
}

func (r *ExamRepository) GetStudentAttempts(ctx context.Context, studentID int64) ([]StudentAttemptSummaryResponse, error) {
	query := `
		SELECT 
			ea.id,
			ea.exam_id,
			e.title,
			c.id,
			c.title,
			ea.started_at,
			ea.expires_at,
			ea.submitted_at,
			ea.status,
			ea.score
		FROM exam_attempts ea
		INNER JOIN exams e ON e.id = ea.exam_id
		INNER JOIN courses c ON c.id = e.course_id
		WHERE ea.student_id = $1
		ORDER BY ea.started_at DESC
	`

	rows, err := r.pool.Query(ctx, query, studentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query student attempts: %w", err)
	}
	defer rows.Close()

	attempts := make([]StudentAttemptSummaryResponse, 0)
	for rows.Next() {
		var item StudentAttemptSummaryResponse
		if err := rows.Scan(
			&item.AttemptID,
			&item.ExamID,
			&item.ExamTitle,
			&item.CourseID,
			&item.CourseTitle,
			&item.StartedAt,
			&item.ExpiresAt,
			&item.SubmittedAt,
			&item.Status,
			&item.Score,
		); err != nil {
			return nil, fmt.Errorf("failed to scan student attempt: %w", err)
		}
		attempts = append(attempts, item)
	}

	return attempts, rows.Err()
}

func (r *ExamRepository) GetExamResultsForTeacher(ctx context.Context, examID, teacherID int64) (*TeacherExamResultsResponse, error) {
	// 1. Verify exam exists, check course ownership, and compute total exam points
	metaQuery := `
		SELECT 
			e.title,
			COALESCE((SELECT SUM(q.points) FROM questions q WHERE q.exam_id = e.id), 0) AS total_points
		FROM exams e
		INNER JOIN courses c ON c.id = e.course_id
		WHERE e.id = $1
	`

	var (
		examTitle     string
		courseOwnerID int64
		totalPoints   int64
	)

	err := r.pool.QueryRow(ctx, metaQuery, examID).Scan(&examTitle, &courseOwnerID, &totalPoints)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrExamNotFound
		}
		return nil, fmt.Errorf("failed to check exam ownership: %w", err)
	}

	if courseOwnerID != teacherID {
		return nil, ErrNotCourseOwner
	}

	// 2. Fetch all student attempts for this exam
	resultsQuery := `
		SELECT 
			ea.id,
			u.id,
			u.name,
			u.email,
			ea.started_at,
			ea.submitted_at,
			ea.status,
			ea.score
		FROM exam_attempts ea
		INNER JOIN users u ON u.id = ea.student_id
		WHERE ea.exam_id = $1
		ORDER BY ea.score DESC NULLS LAST, ea.submitted_at ASC NULLS LAST
	`

	rows, err := r.pool.Query(ctx, resultsQuery, examID)
	if err != nil {
		return nil, fmt.Errorf("failed to query exam results: %w", err)
	}
	defer rows.Close()

	results := make([]StudentExamResultResponse, 0)
	for rows.Next() {
		var row StudentExamResultResponse
		if err := rows.Scan(
			&row.AttemptID,
			&row.StudentID,
			&row.StudentName,
			&row.StudentEmail,
			&row.StartedAt,
			&row.SubmittedAt,
			&row.Status,
			&row.Score,
		); err != nil {
			return nil, fmt.Errorf("failed to scan student result row: %w", err)
		}
		results = append(results, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating exam results: %w", err)
	}

	return &TeacherExamResultsResponse{
		ExamID:      examID,
		ExamTitle:   examTitle,
		TotalPoints: totalPoints,
		Results:     results,
	}, nil
}
