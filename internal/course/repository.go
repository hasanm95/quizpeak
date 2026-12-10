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
	EnrollStudent(ctx context.Context, teacherID, courseID int64, email string) (*Enrollment, error)
	GetCourseByID(ctx context.Context, courseID int64) (*Course, error)
	GetModuleByID(ctx context.Context, moduleID int64) (*Module, error)
	GetEnrolledCourses(ctx context.Context, studentID int64) ([]Course, error)
	GetCourseWithProgress(ctx context.Context, courseID, studentID int64) (*CourseDetailResponse, error)
	UpsertLessonProgress(ctx context.Context, userID, lessonID int64, lastSeen int, isCompleted bool) (*LessonProgress, error)
}

func NewCourseRepository(pool *pgxpool.Pool) *CourseRepository {
	return &CourseRepository{
		pool: pool,
	}
}

var (
	ErrCourseNotFound  = errors.New("course not found")
	ErrModuleNotFound  = errors.New("module not found")
	ErrNotEnrolled     = errors.New("student is not enrolled in this course")
	ErrLessonNotFound  = errors.New("lesson not found")
	ErrStudentNotFound = errors.New("student not found")
	ErrNotCourseOwner  = errors.New("only the teacher who owns this course can enroll students")
)

func (r *CourseRepository) CreateCourse(ctx context.Context, course *Course) error {
	query := `INSERT INTO courses (title, created_by) VALUES($1, $2) RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, course.Title, course.CreatedBy).Scan(&course.ID, &course.CreatedAt, &course.UpdatedAt)
	return err
}

func (r *CourseRepository) CreateModule(ctx context.Context, module *Module) error {
	query := `INSERT INTO modules (title, course_id, sort_order) VALUES($1,$2,$3) RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, module.Title, module.CourseID, module.SortOrder).Scan(&module.ID, &module.CreatedAt, &module.UpdatedAt)

	return err
}

func (r *CourseRepository) CreateLesson(ctx context.Context, lesson *Lesson) error {
	query := `INSERT INTO lessons (title, length, video_url, content, module_id, sort_order) VALUES($1,$2,$3,$4,$5,$6) RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, lesson.Title, lesson.Length, lesson.VideoURL, lesson.Content, lesson.ModuleID, lesson.SortOrder).Scan(&lesson.ID, &lesson.CreatedAt, &lesson.UpdatedAt)

	return err
}

func (r *CourseRepository) GetCourseByID(ctx context.Context, courseID int64) (*Course, error) {
	query := `SELECT id, title, created_by, created_at, updated_at FROM courses WHERE id = $1`

	var course Course
	err := r.pool.QueryRow(ctx, query, courseID).Scan(
		&course.ID,
		&course.Title,
		&course.CreatedBy,
		&course.CreatedAt,
		&course.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCourseNotFound
		}
	}

	return &course, err
}

func (r *CourseRepository) GetModuleByID(ctx context.Context, moduleID int64) (*Module, error) {
	query := `SELECT id, title, course_id, sort_order, created_at, updated_at FROM modules WHERE id = $1`

	var module Module
	err := r.pool.QueryRow(ctx, query, moduleID).Scan(
		&module.ID,
		&module.Title,
		&module.CourseID,
		&module.SortOrder,
		&module.CreatedAt,
		&module.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrModuleNotFound
		}
	}

	return &module, err
}

func (r *CourseRepository) GetEnrolledCourses(ctx context.Context, studentID int64) ([]Course, error) {
	query := `SELECT c.id, c.title, c.created_by, c.created_at, c.updated_at FROM courses c INNER JOIN course_enrollments e ON e.course_id = c.id WHERE e.student_id = $1 ORDER BY e.created_at DESC`

	rows, err := r.pool.Query(ctx, query, studentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query enrolled courses: %w", err)
	}
	defer rows.Close()

	courses := make([]Course, 0)
	for rows.Next() {
		var course Course
		if err := rows.Scan(&course.ID, &course.Title, &course.CreatedBy, &course.CreatedAt, &course.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan course: %w", err)
		}
		courses = append(courses, course)
	}

	return courses, rows.Err()
}

func (r *CourseRepository) GetCourseWithProgress(ctx context.Context, courseID, studentID int64) (*CourseDetailResponse, error) {
	// 1. Fetch courses and verify student enrollment
	courseQuery := `SELECT c.id, c.title, c.created_by, c.created_at, c.updated_at, (ce.student_id IS NOT NULL) AS is_enrolled FROM courses c LEFT JOIN course_enrollments ce ON ce.course_id = c.id AND ce.student_id = $2 WHERE c.id = $1`

	var course Course
	var isEnrolled bool
	err := r.pool.QueryRow(ctx, courseQuery, courseID, studentID).Scan(
		&course.ID,
		&course.Title,
		&course.CreatedBy,
		&course.CreatedAt,
		&course.UpdatedAt,
		&isEnrolled,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCourseNotFound
		}
		return nil, fmt.Errorf("failed to get course: %w", err)
	}

	if !isEnrolled {
		return nil, ErrNotEnrolled
	}

	// 2. Fetch modules, lessons, and student's lesson_progress
	curriculumQuery := `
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

	rows, err := r.pool.Query(ctx, curriculumQuery, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to query course curriculum: %w", err)
	}
	defer rows.Close()

	modules := make([]ModuleDetailResponse, 0)
	moduleIndexMap := make(map[int64]int)
	totalLessons := 0
	completedLessons := 0

	for rows.Next() {
		var (
			moduleID        int64
			moduleTitle     string
			moduleSortOrder int
			lessonID        *int64
			lessonTitle     *string
			lessonLength    *int
			videoURL        *string
			content         *string
			lessonSortOrder *int
			lastSeen        int
			isCompleted     bool
		)

		if err := rows.Scan(
			&moduleID,
			&moduleTitle,
			&moduleSortOrder,
			&lessonID,
			&lessonTitle,
			&lessonLength,
			&videoURL,
			&content,
			&lessonSortOrder,
			&lastSeen,
			&isCompleted,
		); err != nil {
			return nil, fmt.Errorf("failed to scan curriculum row: %w", err)
		}

		idx, exists := moduleIndexMap[moduleID]
		if !exists {
			modules = append(modules, ModuleDetailResponse{
				ID:        moduleID,
				CourseID:  courseID,
				Title:     moduleTitle,
				SortOrder: moduleSortOrder,
				Lessons:   make([]LessonDetailResponse, 0),
			})
			idx = len(modules) - 1
			moduleIndexMap[moduleID] = idx
		}

		if lessonID != nil {
			totalLessons++
			if isCompleted {
				completedLessons++
			}
			modules[idx].Lessons = append(modules[idx].Lessons, LessonDetailResponse{
				ID:          *lessonID,
				ModuleID:    moduleID,
				Title:       *lessonTitle,
				Length:      *lessonLength,
				VideoURL:    videoURL,
				Content:     content,
				SortOrder:   *lessonSortOrder,
				LastSeen:    lastSeen,
				IsCompleted: isCompleted,
			})
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating curriculum rows: %w", err)
	}

	return &CourseDetailResponse{
		Course:           course.ToResponse(),
		TotalLessons:     totalLessons,
		CompletedLessons: completedLessons,
		Modules:          modules,
	}, nil
}

func (r *CourseRepository) UpsertLessonProgress(ctx context.Context, userID, lessonID int64, lastSeen int, isCompleted bool) (*LessonProgress, error) {
	// 1. Verify the lesson exist and student is enrolled in course
	accessQuery := `
		SELECT (ce.student_id IS NOT NULL) AS is_enrolled FROM lessons l
		INNER JOIN modules m ON m.id = l.module_id
		LEFT JOIN course_enrollments ce ON ce.course_id = m.course_id AND ce.student_id = $2
		WHERE l.id = $1
	`

	var isEnrolled bool
	err := r.pool.QueryRow(ctx, accessQuery, lessonID, userID).Scan(&isEnrolled)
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
	upsertQuery := `
		INSERT INTO lesson_progress (user_id, lesson_id, last_seen, is_completed)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, lesson_id)
		DO UPDATE SET
			last_seen = EXCLUDED.last_seen,
			is_completed = lesson_progress.is_completed OR EXCLUDED.is_completed
		RETURNING user_id, lesson_id, last_seen, is_completed
	`
	var progress LessonProgress
	err = r.pool.QueryRow(ctx, upsertQuery, userID, lessonID, lastSeen, isCompleted).Scan(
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

func (r *CourseRepository) EnrollStudent(ctx context.Context, teacherID, courseID int64, email string) (*Enrollment, error) {
	// 1. Verify the course exists and the teacher owns it.
	var ownerID *int64
	err := r.pool.QueryRow(ctx, `SELECT created_by FROM courses WHERE id = $1`, courseID).Scan(&ownerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCourseNotFound
		}
		return nil, fmt.Errorf("failed to load course owner: %w", err)
	}
	if ownerID == nil || *ownerID != teacherID {
		return nil, ErrNotCourseOwner
	}

	// 2. Resolve the student by email.
	var studentID int64
	err = r.pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1 AND role = 'student'`, email).Scan(&studentID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrStudentNotFound
		}
		return nil, fmt.Errorf("failed to find student: %w", err)
	}

	// 3. Enroll (idempotent).
	_, err = r.pool.Exec(ctx, `INSERT INTO course_enrollments (student_id, course_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, studentID, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to enroll student: %w", err)
	}

	return &Enrollment{StudentID: studentID, CourseID: courseID}, nil
}
