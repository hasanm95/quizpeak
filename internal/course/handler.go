package course

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/hasanm95/quizpeak/internal/httpx"
	"github.com/hasanm95/quizpeak/internal/middleware"
)

type CourseHandler struct {
	svc CourseServiceInterface
}

func NewCourseHandler(svc CourseServiceInterface) *CourseHandler {
	return &CourseHandler{svc: svc}
}

func (h *CourseHandler) CreateCourse(w http.ResponseWriter, r *http.Request) {
	var req CreateCourseRequest

	if !httpx.DecodeAndValidate(w, r, &req) {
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
		if errors.Is(err, ErrCourseNotFound) {
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "failed to create module")
		return
	}

	httpx.JSON(w, http.StatusCreated, module)
}

func (h *CourseHandler) CreateLesson(w http.ResponseWriter, r *http.Request) {
	var req CreateLessonRequest

	if !httpx.DecodeAndValidate(w, r, &req) {
		return
	}

	idStr := chi.URLParam(r, "id")
	moduleId, err := strconv.Atoi(idStr)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid module id")
		return
	}

	lesson, err := h.svc.CreateLesson(r.Context(), req.Title, req.Length, req.VideoURL, req.Content, moduleId, req.SortOrder)

	if err != nil {
		if errors.Is(err, ErrModuleNotFound) {
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "failed to create lesson")
		return
	}

	httpx.JSON(w, http.StatusCreated, lesson)
}

func (h *CourseHandler) GetEnrolledCourses(w http.ResponseWriter, r *http.Request) {
	student_id, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	courses, err := h.svc.GetEnrolledCourses(r.Context(), student_id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to fetch enrolled courses")
		return
	}

	httpx.JSON(w, http.StatusOK, courses)
}

func (h *CourseHandler) GetCourseDetail(w http.ResponseWriter, r *http.Request) {
	student_id, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	course_id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || course_id <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid course id")
		return
	}

	detail, err := h.svc.GetCourseWithProgress(r.Context(), course_id, student_id)

	if err != nil {
		switch {
		case errors.Is(err, ErrCourseNotFound):
			httpx.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrNotEnrolled):
			httpx.Error(w, http.StatusForbidden, err.Error())
		default:
			httpx.Error(w, http.StatusInternalServerError, "failed to fetch course details")
		}
		return
	}

	httpx.JSON(w, http.StatusOK, detail)
}

func (h *CourseHandler) UpdateLessonProgress(w http.ResponseWriter, r *http.Request) {
	student_id, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	lesson_id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || lesson_id <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid lesson id")
		return
	}

	var req UpdateLessonProgressRequest
	if !httpx.DecodeAndValidate(w, r, &req) {
		return
	}

	progress, err := h.svc.UpdateLessonProgress(r.Context(), student_id, lesson_id, *req.LastSeen, *req.IsCompleted)
	if err != nil {
		switch {
		case errors.Is(err, ErrLessonNotFound):
			httpx.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrNotEnrolled):
			httpx.Error(w, http.StatusForbidden, err.Error())
		default:
			httpx.Error(w, http.StatusInternalServerError, "failed to update lesson progress")
		}
		return
	}

	httpx.JSON(w, http.StatusOK, progress)
}
