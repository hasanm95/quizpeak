package course

import (
	"net/http"

	"github.com/hasanm95/quizpeak/internal/httpx"
)

type CourseHandler struct {
	svc CourseServiceInterface
}

func NewCourseHandler(svc CourseServiceInterface) *CourseHandler {
	return &CourseHandler{svc: svc}
}

func (h *CourseHandler) CreateCourse(w http.ResponseWriter, r *http.Request)  {
	var req CreateCourseRequest

	if !httpx.DecodeAndValidate(w,r, &req) {
		return
	}

	course, err := h.svc.CreateCourse(r.Context(), req.Title)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to create course")
	}

	httpx.JSON(w, http.StatusCreated, course)
}