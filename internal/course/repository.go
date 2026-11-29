package course

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CourseRepository struct {
	pool *pgxpool.Pool
}

type CourseRepositoryInterface interface {
	CreateCourse(ctx context.Context, course *Course) error
}

func NewCourseRepository(pool *pgxpool.Pool) *CourseRepository {
	return &CourseRepository{
		pool: pool,
	}
}

func (r *CourseRepository) CreateCourse(ctx context.Context, course *Course) error {
	query := `INSERT INTO courses (title) VALUES($1) returning id`;
	err := r.pool.QueryRow(ctx, query, course.Title).Scan(&course.ID)

	return err
}