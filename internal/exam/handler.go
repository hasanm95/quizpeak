package exam

import (
	"errors"
	"net/http"

	"github.com/go-chi/jwtauth/v5"
	"github.com/hasanm95/quizpeak/internal/httpx"
)

type ExamHandler struct {
	svc ExamServiceInterface
}

func NewExamHandler(svc ExamServiceInterface) *ExamHandler {
	return &ExamHandler{
		svc: svc,
	}
}

func (h *ExamHandler) CreateExam(w http.ResponseWriter, r *http.Request){
	var req CreateExamRequest

	if !httpx.DecodeAndValidate(w, r, &req) {
		return
	}

	_, claims, err := jwtauth.FromContext(r.Context())

	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	var userID int64
	if idFloat, ok := claims["user_id"].(float64); ok {
		userID = int64(idFloat)
	}

	exam, err := h.svc.CreateExam(r.Context(), 
		req.Title, 
		req.Description, 
		req.TimeLimitSeconds, 
		req.OpensAt, 
		req.IsPublished, 
		userID, 
		req.CourseID,
	)
	if err != nil {
		if errors.Is(err, ErrCourseNotFound){
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "failed to create exam")
		return
	}

	httpx.JSON(w, http.StatusCreated, exam)
}