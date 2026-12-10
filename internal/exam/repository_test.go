package exam

import (
	"context"
	"testing"
	"time"

	"github.com/pashagolub/pgxmock/v6"
)

func TestSubmitAttempt_IdempotentOnAlreadySubmitted(t *testing.T) {
	mockPool, err := pgxmock.NewPool(pgxmock.QueryMatcherOption(pgxmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("failed to create pgxmock pool: %v", err)
	}
	defer mockPool.Close()

	repo := NewExamRepository(mockPool)

	var (
		studentID   int64 = 42
		attemptID   int64 = 100
		examID      int64 = 10
		startedAt         = time.Now().Add(-20 * time.Minute).UTC()
		expiresAt         = time.Now().Add(10 * time.Minute).UTC()
		submittedAt       = time.Now().Add(-5 * time.Minute).UTC()
		savedScore        = 85
	)

	// 1. Expect transaction start
	mockPool.ExpectBegin()

	// 2. Simulate locking an attempt row that is ALREADY "submitted"
	rows := pgxmock.NewRows([]string{
		"exam_id",
		"student_id",
		"started_at",
		"expires_at",
		"submitted_at",
		"status",
		"score",
	}).AddRow(
		examID,
		studentID,
		startedAt,
		expiresAt,
		&submittedAt,
		"submitted",
		&savedScore,
	)

	mockPool.ExpectQuery(`SELECT exam_id, student_id, started_at, expires_at, submitted_at, status, score FROM exam_attempts WHERE id = $1 FOR UPDATE`).
		WithArgs(attemptID).
		WillReturnRows(rows)

	// 3. Expect NO score calculation and NO UPDATE query—just rollback/commit
	mockPool.ExpectRollback()

	// Act: Call submit on an already-submitted attempt
	attempt, err := repo.SubmitAttempt(context.Background(), studentID, attemptID)

	// Assert: Returns success (nil error) and the unchanged existing attempt
	if err != nil {
		t.Fatalf("expected nil error on duplicate submit, got %v", err)
	}
	if attempt == nil {
		t.Fatal("expected existing ExamAttempt, got nil")
	}
	if attempt.ID != attemptID {
		t.Errorf("expected attempt ID %d, got %d", attemptID, attempt.ID)
	}
	if attempt.Status != "submitted" {
		t.Errorf("expected status 'submitted', got %q", attempt.Status)
	}
	if attempt.Score == nil || *attempt.Score != savedScore {
		t.Errorf("expected unchanged score %d, got %v", savedScore, attempt.Score)
	}
	if attempt.SubmittedAt == nil || !attempt.SubmittedAt.Equal(submittedAt) {
		t.Errorf("expected original submitted_at %v, got %v", submittedAt, attempt.SubmittedAt)
	}

	if err := mockPool.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled pgxmock expectations: %v", err)
	}
}

func TestSubmitAttempt_PastExpiresAtMarksExpiredAndScores(t *testing.T) {
	mockPool, err := pgxmock.NewPool(pgxmock.QueryMatcherOption(pgxmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("failed to create pgxmock pool: %v", err)
	}
	defer mockPool.Close()

	repo := NewExamRepository(mockPool)

	var (
		studentID       int64 = 42
		attemptID       int64 = 100
		examID          int64 = 10
		startedAt             = time.Now().Add(-35 * time.Minute).UTC()
		expiresAt             = time.Now().Add(-5 * time.Minute).UTC() // Expired 5 mins ago
		submittedAt           = time.Now().UTC()
		calculatedScore       = 70
	)

	// 1. Expect transaction start
	mockPool.ExpectBegin()

	// 2. Simulate an "in_progress" row whose expires_at is in the past
	rows := pgxmock.NewRows([]string{
		"exam_id",
		"student_id",
		"started_at",
		"expires_at",
		"submitted_at",
		"status",
		"score",
	}).AddRow(
		examID,
		studentID,
		startedAt,
		expiresAt,
		nil,
		"in_progress",
		nil,
	)

	mockPool.ExpectQuery(`SELECT exam_id, student_id, started_at, expires_at, submitted_at, status, score FROM exam_attempts WHERE id = $1 FOR UPDATE`).
		WithArgs(attemptID).
		WillReturnRows(rows)

	// 3. Expect score calculation to still run
	scoreRows := pgxmock.NewRows([]string{"coalesce"}).AddRow(calculatedScore)
	mockPool.ExpectQuery(`SELECT COALESCE(SUM(q.points), 0)
		FROM questions q
		INNER JOIN attempt_answers aa 
			ON aa.question_id = q.id 
			AND aa.attempt_id = $1
		INNER JOIN options o 
			ON o.id = aa.selected_option_id 
			AND o.is_correct = true
		WHERE q.exam_id = $2`).
		WithArgs(attemptID, examID).
		WillReturnRows(scoreRows)

	// 4. Expect UPDATE to set status = 'expired' and save the score
	updatedRows := pgxmock.NewRows([]string{
		"id", "exam_id", "student_id", "started_at", "expires_at", "submitted_at", "status", "score",
	}).AddRow(
		attemptID, examID, studentID, startedAt, expiresAt, &submittedAt, "expired", &calculatedScore,
	)

	mockPool.ExpectQuery(`UPDATE exam_attempts SET submitted_at = now(), status = $1, score = $2 WHERE id = $3 RETURNING id, exam_id, student_id, started_at, expires_at, submitted_at, status, score`).
		WithArgs("expired", calculatedScore, attemptID).
		WillReturnRows(updatedRows)

	// 5. Expect commit
	mockPool.ExpectCommit()

	// Act
	attempt, err := repo.SubmitAttempt(context.Background(), studentID, attemptID)

	// Assert
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if attempt.Status != "expired" {
		t.Errorf("expected status 'expired', got %q", attempt.Status)
	}
	if attempt.Score == nil || *attempt.Score != calculatedScore {
		t.Errorf("expected score %d, got %v", calculatedScore, attempt.Score)
	}

	if err := mockPool.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled pgxmock expectations: %v", err)
	}
}

func TestGetAttemptResult_AllowsExpiredAttempt(t *testing.T) {
	mockPool, err := pgxmock.NewPool(pgxmock.QueryMatcherOption(pgxmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("failed to create pgxmock pool: %v", err)
	}
	defer mockPool.Close()

	repo := NewExamRepository(mockPool)

	var (
		studentID        int64 = 42
		attemptID        int64 = 100
		examID           int64 = 10
		startedAt              = time.Now().Add(-35 * time.Minute).UTC()
		submittedAt            = time.Now().UTC()
		score                  = 70
		questionID       int64 = 1
		questionTitle          = "What is 2 + 2?"
		questionPoints   int64 = 70
		questionOrder          = 1
		optionID         int64 = 11
		optionText             = "4"
		optionIsCorrect        = true
		selectedOptionID int64 = 11
	)

	rows := pgxmock.NewRows([]string{
		"id", "exam_id", "title", "student_id", "started_at", "submitted_at", "status", "score",
		"q_id", "q_title", "q_points", "sort_order",
		"o_id", "option_text", "is_correct", "selected_option_id",
	}).AddRow(
		attemptID, examID, "Math Quiz", studentID, startedAt, &submittedAt, "expired", &score,
		&questionID, &questionTitle, &questionPoints, &questionOrder,
		&optionID, &optionText, &optionIsCorrect, &selectedOptionID,
	)

	mockPool.ExpectQuery(`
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
	`).
		WithArgs(attemptID).
		WillReturnRows(rows)

	res, err := repo.GetAttemptResult(context.Background(), attemptID, studentID)

	if err != nil {
		t.Fatalf("expected nil error for expired attempt result, got %v", err)
	}
	if res == nil {
		t.Fatal("expected AttemptResultResponse, got nil")
	}
	if res.Score != score {
		t.Errorf("expected score %d, got %d", score, res.Score)
	}
	if len(res.Questions) != 1 || res.Questions[0].EarnedPoints != questionPoints {
		t.Errorf("expected earned points %d, got %+v", questionPoints, res.Questions)
	}

	if err := mockPool.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled pgxmock expectations: %v", err)
	}
}

func TestSubmitAttempt_IdempotentOnExpired(t *testing.T) {
	mockPool, err := pgxmock.NewPool(pgxmock.QueryMatcherOption(pgxmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("failed to create pgxmock pool: %v", err)
	}
	defer mockPool.Close()

	repo := NewExamRepository(mockPool)

	var (
		studentID   int64 = 42
		attemptID   int64 = 100
		examID      int64 = 10
		startedAt         = time.Now().Add(-40 * time.Minute).UTC()
		expiresAt         = time.Now().Add(-10 * time.Minute).UTC()
		submittedAt       = time.Now().Add(-15 * time.Minute).UTC()
		savedScore        = 85
	)

	// 1. Expect transaction start
	mockPool.ExpectBegin()

	// 2. Simulate locking an attempt row that is ALREADY "expired"
	rows := pgxmock.NewRows([]string{
		"exam_id",
		"student_id",
		"started_at",
		"expires_at",
		"submitted_at",
		"status",
		"score",
	}).AddRow(
		examID,
		studentID,
		startedAt,
		expiresAt,
		&submittedAt,
		"expired",
		&savedScore,
	)

	mockPool.ExpectQuery(`SELECT exam_id, student_id, started_at, expires_at, submitted_at, status, score FROM exam_attempts WHERE id = $1 FOR UPDATE`).
		WithArgs(attemptID).
		WillReturnRows(rows)

	// 3. Expect NO score calculation and NO UPDATE query—just rollback
	mockPool.ExpectRollback()

	// Act: repeat submit on an already-expired attempt
	attempt, err := repo.SubmitAttempt(context.Background(), studentID, attemptID)

	// Assert: idempotent success with the unchanged attempt
	if err != nil {
		t.Fatalf("expected nil error on repeat submit of expired attempt, got %v", err)
	}
	if attempt == nil {
		t.Fatal("expected existing ExamAttempt, got nil")
	}
	if attempt.Status != "expired" {
		t.Errorf("expected status 'expired', got %q", attempt.Status)
	}
	if attempt.Score == nil || *attempt.Score != savedScore {
		t.Errorf("expected unchanged score %d, got %v", savedScore, attempt.Score)
	}

	if err := mockPool.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled pgxmock expectations: %v", err)
	}
}
