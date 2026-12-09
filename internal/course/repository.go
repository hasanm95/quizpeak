package course

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CourseRepository struct {
	pool *pgxpool.Pool
}

type CourseRepositoryInterface interface {
	CreateCourse(ctx context.Context, course *Course) error
	CreateModule(ctx context.Context, module *Module) error
	CreateLesson(ctx context.Context, lesson *Lesson) error
	GetCourseByID(ctx context.Context, id int) (*Course, error)
	GetModuleByID(ctx context.Context, id int) (*Module, error)
	GetEnrolledCourses(ctx context.Context, student_id int64) ([]Course, error)
	GetCourseWithProgress(ctx context.Context, course_id, student_id int64) (*CourseDetailResponse, error)
	UpsertLessonProgress(ctx context.Context, user_id, lesson_id int64, last_seen int, is_completed bool) (*LessonProgress, error)
}

func NewCourseRepository(pool *pgxpool.Pool) *CourseRepository {
	return &CourseRepository{
		pool: pool,
	}
}

var (
	ErrCourseNotFound = errors.New("course not found")
	ErrModuleNotFound = errors.New("module not found")
	ErrNotEnrolled    = errors.New("student is not enrolled in this course")
	ErrLessonNotFound = errors.New("lesson not found")
)

func (r *CourseRepository) CreateCourse(ctx context.Context, course *Course) error {
	query := `INSERT INTO courses (title) VALUES($1) RETURNING id`
	err := r.pool.QueryRow(ctx, query, course.Title).Scan(&course.ID)
	return err
}

func (r *CourseRepository) CreateModule(ctx context.Context, module *Module) error {
	query := `INSERT INTO modules (title, course_id, sort_order) VALUES($1,$2,$3) RETURNING id`
	err := r.pool.QueryRow(ctx, query, module.Title, module.CourseID, module.SortOrder).Scan(&module.ID)

	return err
}

func (r *CourseRepository) CreateLesson(ctx context.Context, lesson *Lesson) error {
	query := `INSERT INTO lessons (title, length, video_url, content, module_id, sort_order) VALUES($1,$2,$3,$4,$5,$6) RETURNING id`
	err := r.pool.QueryRow(ctx, query, lesson.Title, lesson.Length, lesson.VideoURL, lesson.Content, lesson.ModuleID, lesson.SortOrder).Scan(&lesson.ID)

	return err
}

func (r *CourseRepository) GetCourseByID(ctx context.Context, id int) (*Course, error) {
	query := `SELECT id, title FROM courses WHERE id = $1`

	var course Course
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&course.ID,
		&course.Title,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCourseNotFound
		}
	}

	return &course, err
}

func (r *CourseRepository) GetModuleByID(ctx context.Context, id int) (*Module, error) {
	query := `SELECT id, title, course_id, sort_order FROM modules WHERE id = $1`

	var module Module
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&module.ID,
		&module.Title,
		&module.CourseID,
		&module.SortOrder,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrModuleNotFound
		}
	}

	return &module, err
}

func (r *CourseRepository) GetEnrolledCourses(ctx context.Context, student_id int64) ([]Course, error) {
	query := `SELECT c.id, c.title FROM courses c INNER JOIN course_enrollments e ON e.course_id = c.id WHERE e.student_id = $1 ORDER BY e.created_at DESC`

	rows, err := r.pool.Query(ctx, query, student_id)
	if err != nil {
		return nil, fmt.Errorf("failed to query enrolled courses: %w", err)
	}
	defer rows.Close()

	courses := make([]Course, 0)
	for rows.Next() {
		var c Course
		if err := rows.Scan(&c.ID, &c.Title); err != nil {
			return nil, fmt.Errorf("failed to scan course: %w", err)
		}
		courses = append(courses, c)
	}

	return courses, rows.Err()
}

func (r *CourseRepository) GetCourseWithProgress(ctx context.Context, course_id, student_id int64) (*CourseDetailResponse, error) {
	// 1. Fetch courses and verify student enrollment
	course_query := `SELECT c.id, c.title, (ce.student_id IS NOT NULL) AS is_enrolled FROM courses c LEFT JOIN course_enrollments ce ON ce.course_id = c.id AND ce.student_id = $2 WHERE c.id = $1`

	var c Course
	var is_enrolled bool
	err := r.pool.QueryRow(ctx, course_query, course_id, student_id).Scan(
		&c.ID,
		&c.Title,
		&is_enrolled,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCourseNotFound
		}
		return nil, fmt.Errorf("failed to get course: %w", err)
	}

	if !is_enrolled {
		return nil, ErrNotEnrolled
	}

	// 2. Fetch modules, lessons, and student's lesson_progress
	curriculum_query := `
		SELECT
			m.id,
			m.title,
			m.sort_order,
			l.id,
			l.title,
			l.length,
			l.video_url,
			l.content,
			l.sort_order,
			COALESCE(lp.last_seen, 0) AS last_seen,
			COALESCE(lp.is_completed, false) AS is_completed
		FROM modules m
		LEFT JOIN lessons l ON l.module_id = m.id
		LEFT JOIN lesson_progress lp ON lp.lesson_id = l.id
		WHERE m.course_id = $1
		ORDER BY m.sort_order ASC, m.id ASC, l.sort_order ASC, l.id ASC
	`

	rows, err := r.pool.Query(ctx, curriculum_query, course_id)
	if err != nil {
		return nil, fmt.Errorf("failed to query course curriculum: %w", err)
	}
	defer rows.Close()

	modules := make([]ModuleWithLessons, 0)
	module_index_map := make(map[int64]int)
	total_lessons := 0
	completed_lessons := 0

	for rows.Next() {
		var (
			mod_id         int64
			mod_title      string
			mod_sort_order int
			lesson_id      *int64
			lesson_title   *string
			lesson_length  *int
			video_url      *string
			content        *string
			lesson_order   *int
			last_seen      int
			is_completed   bool
		)

		if err := rows.Scan(
			&mod_id,
			&mod_title,
			&mod_sort_order,
			&lesson_id,
			&lesson_title,
			&lesson_length,
			&video_url,
			&content,
			&lesson_order,
			&last_seen,
			&is_completed,
		); err != nil {
			return nil, fmt.Errorf("failed to scan curriculum row: %w", err)
		}

		idx, exists := module_index_map[mod_id]
		if !exists {
			modules = append(modules, ModuleWithLessons{
				ID:        mod_id,
				CourseID:  course_id,
				Title:     mod_title,
				SortOrder: mod_sort_order,
				Lessons:   make([]LessonWithProgress, 0),
			})
			idx = len(modules) - 1
			module_index_map[mod_id] = idx
		}

		if lesson_id != nil {
			total_lessons++
			if is_completed {
				completed_lessons++
			}
			modules[idx].Lessons = append(modules[idx].Lessons, LessonWithProgress{
				ID:          *lesson_id,
				ModuleID:    mod_id,
				Title:       *lesson_title,
				Length:      *lesson_length,
				VideoURL:    video_url,
				Content:     content,
				SortOrder:   *lesson_order,
				LastSeen:    last_seen,
				IsCompleted: is_completed,
			})
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating curriculum rows: %w", err)
	}

	return &CourseDetailResponse{
		Course:           c,
		TotalLessons:     total_lessons,
		CompletedLessons: completed_lessons,
		Modules:          modules,
	}, nil
}

func (r *CourseRepository) UpsertLessonProgress(ctx context.Context, user_id, lesson_id int64, last_seen int, is_completed bool) (*LessonProgress, error) {
	// 1. Verify the lesson exist and student is enrolled in course
	access_query := `
		SELECT (ce.student_id IS NOT NULL) AS is_enrolled FROM lessons l
		INNER JOIN modules m ON m.id = l.module_id
		LEFT JOIN course_enrollments ce ON ce.course_id = m.course_id AND ce.student_id = $2
		WHERE l.id = $1
	`

	var isEnrolled bool
	err := r.pool.QueryRow(ctx, access_query, lesson_id, user_id).Scan(&isEnrolled)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLessonNotFound
		}
		return nil, fmt.Errorf("failed to check lesson access: %w", err)
	}

	if !isEnrolled {
		return nil, ErrNotEnrolled
	}

	// 2. Upsert progress
	upsert_query := `
		INSERT INTO lesson_progress (user_id, lesson_id, last_seen, is_completed)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, lesson_id)
		DO UPDATE SET
			last_seen = EXCLUDED.last_seen,
			is_completed = lesson_progress.is_completed OR EXCLUDED.is_completed
		RETURNING user_id, lesson_id, last_seen, is_completed
	`
	var progress LessonProgress
	err = r.pool.QueryRow(ctx, upsert_query, user_id, lesson_id, last_seen, is_completed).Scan(
		&progress.UserID,
		&progress.LessonID,
		&progress.LastSeen,
		&progress.IsCompleted,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to upsert lesson progress: %w", err)
	}

	return &progress, nil
}
