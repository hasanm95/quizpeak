package exam

import "github.com/jackc/pgx/v5/pgxpool"

type ExamRepository struct {
	pool *pgxpool.Pool
}

type ExamRepositoryInterface interface {
	
}

func NewExamRepository(pool *pgxpool.Pool) *ExamRepository {
	return &ExamRepository{
		pool: pool,
	}
}