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
	CreateModule(ctx context.Context, module *Module) error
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

func (r *CourseRepository) CreateModule(ctx context.Context, module *Module) error {
	query := `INSERT INTO modules (title, course_id, sort_order) VALUES($1,$2,$3) returning id`
	err := r.pool.QueryRow(ctx, query, module.Title, module.CourseID, module.SortOrder).Scan(&module.ID)

	return err
}