package exam

type ExamService struct {
	repo ExamRepositoryInterface
}

type ExamServiceInterface interface {}

func NewExamService(repo ExamRepositoryInterface) *ExamService {
	return &ExamService{
		repo: repo,
	}
}