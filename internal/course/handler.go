package course

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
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
		return
	}

	httpx.JSON(w, http.StatusCreated, course)
}

func (h *CourseHandler) CreateModule(w http.ResponseWriter, r *http.Request) {
	var req CreateModuleRequest

	if !httpx.DecodeAndValidate(w, r, &req) {
		return
	}

	idStr := chi.URLParam(r, "id")
	courseId, err := strconv.Atoi(idStr)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid course id")
		return
	}



	module, err := h.svc.CreateModule(r.Context(), courseId, req.Title, req.SortOrder)

	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to create module")
		return
	}

	httpx.JSON(w, http.StatusCreated, module)
}