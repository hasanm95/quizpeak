package exam

import "net/http"

type ExamHandler struct {
	svc ExamServiceInterface
}

func NewExamHandler(svc ExamServiceInterface) *ExamHandler {
	return &ExamHandler{
		svc: svc,
	}
}

func (h *ExamHandler) CreateExam(w http.ResponseWriter, r *http.Request){
	
}