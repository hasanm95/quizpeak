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
}

func NewCourseRepository(pool *pgxpool.Pool) *CourseRepository {
	return &CourseRepository{
		pool: pool,
	}
}

var (
	ErrCourseNotFound = errors.New("course not found")
	ErrModuleNotFound = errors.New("module not found")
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
