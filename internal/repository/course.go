package repository

import (
	"context"

	"github.com/hasanm95/quizpeak/internal/model"
)

func (r *Repository) CreateCourse(ctx context.Context, course *model.Course) error {
	query := `INSERT INTO courses (title) VALUES($1) returning id`;
	err := r.pool.QueryRow(ctx, query, course.Title).Scan(&course.ID)

	return err
}