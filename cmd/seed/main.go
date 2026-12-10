package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// Seeds a load-test dataset: N students enrolled in one course, one published
// exam with Q questions (4 options each, the first correct). It is idempotent:
// it first removes previous load-test rows (matched by marker emails/title).
//
// Usage:
//
//	DATABASE_URL=... go run ./cmd/seed -students 5000 -questions 30
func main() {
	students := flag.Int("students", 5000, "number of students to create")
	questions := flag.Int("questions", 30, "number of questions in the load-test exam")
	password := flag.String("password", "password123", "password for every seeded user")
	out := flag.String("out", "loadtest/seed.json", "path to write the seed metadata for k6")
	flag.Parse()

	if err := run(context.Background(), *students, *questions, *password, *out); err != nil {
		fmt.Fprintln(os.Stderr, "seed failed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, students, questions int, password, out string) error {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5433/quizpeak_db?sslmode=disable"
	}

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx)

	// Remove a previous run (marker-scoped only). Courses first so the
	// created_by reference to the teacher does not block the user delete.
	if _, err := tx.Exec(ctx, `DELETE FROM courses WHERE title = 'Load Test Course'`); err != nil {
		return fmt.Errorf("cleanup courses: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM users WHERE email = 'load-teacher@load.test' OR email LIKE 'load-student-%@load.test'`); err != nil {
		return fmt.Errorf("cleanup users: %w", err)
	}

	var teacherID int64
	if err := tx.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, role) VALUES ('load-teacher@load.test', $1, 'teacher') RETURNING id`,
		string(hash),
	).Scan(&teacherID); err != nil {
		return fmt.Errorf("insert teacher: %w", err)
	}

	var courseID int64
	if err := tx.QueryRow(ctx,
		`INSERT INTO courses (title, created_by) VALUES ('Load Test Course', $1) RETURNING id`,
		teacherID,
	).Scan(&courseID); err != nil {
		return fmt.Errorf("insert course: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO users (email, password_hash, role)
		SELECT 'load-student-' || g || '@load.test', $1, 'student'
		FROM generate_series(1, $2::int) AS g`, string(hash), students); err != nil {
		return fmt.Errorf("insert students: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO course_enrollments (student_id, course_id)
		SELECT id, $1 FROM users WHERE email LIKE 'load-student-%@load.test'
		ON CONFLICT DO NOTHING`, courseID); err != nil {
		return fmt.Errorf("enroll students: %w", err)
	}

	var examID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO exams (title, description, time_limit_seconds, opens_at, is_published, created_by, course_id)
		VALUES ('Load Test Exam', '', 3600, now() - interval '1 minute', true, $1, $2)
		RETURNING id`, teacherID, courseID).Scan(&examID); err != nil {
		return fmt.Errorf("insert exam: %w", err)
	}

	for i := 1; i <= questions; i++ {
		var questionID int64
		if err := tx.QueryRow(ctx,
			`INSERT INTO questions (exam_id, title, points, sort_order) VALUES ($1, $2, 1, $3) RETURNING id`,
			examID, fmt.Sprintf("Question %d", i), i,
		).Scan(&questionID); err != nil {
			return fmt.Errorf("insert question %d: %w", i, err)
		}
		for j, text := range []string{"A", "B", "C", "D"} {
			if _, err := tx.Exec(ctx,
				`INSERT INTO options (question_id, option_text, is_correct) VALUES ($1, $2, $3)`,
				questionID, text, j == 0,
			); err != nil {
				return fmt.Errorf("insert option for question %d: %w", i, err)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	seed := map[string]any{
		"exam_id":   examID,
		"questions": questions,
		"students":  students,
	}
	data, err := json.MarshalIndent(seed, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		return err
	}

	fmt.Printf("seeded %d students, course id=%d, exam id=%d, questions=%d\n", students, courseID, examID, questions)
	fmt.Printf("wrote %s\n", out)
	return nil
}
