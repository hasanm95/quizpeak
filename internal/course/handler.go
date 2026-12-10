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

	teacherID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	course, err := h.svc.CreateCourse(r.Context(), req.Title, teacherID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to create course")
		return
	}

	httpx.JSON(w, http.StatusCreated, course.ToResponse())
}

func (h *CourseHandler) CreateModule(w http.ResponseWriter, r *http.Request) {
	var req CreateModuleRequest

	if !httpx.DecodeAndValidate(w, r, &req) {
		return
	}

	courseID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || courseID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid course id")
		return
	}

	module, err := h.svc.CreateModule(r.Context(), courseID, req.Title, req.SortOrder)
	if err != nil {
		if errors.Is(err, ErrCourseNotFound) {
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "failed to create module")
		return
	}

	httpx.JSON(w, http.StatusCreated, module.ToResponse())
}

func (h *CourseHandler) CreateLesson(w http.ResponseWriter, r *http.Request) {
	var req CreateLessonRequest

	if !httpx.DecodeAndValidate(w, r, &req) {
		return
	}

	moduleID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || moduleID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid module id")
		return
	}

	lesson, err := h.svc.CreateLesson(r.Context(), req.Title, req.Length, req.VideoURL, req.Content, moduleID, req.SortOrder)

	if err != nil {
		if errors.Is(err, ErrModuleNotFound) {
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "failed to create lesson")
		return
	}

	httpx.JSON(w, http.StatusCreated, lesson.ToResponse())
}

func (h *CourseHandler) GetEnrolledCourses(w http.ResponseWriter, r *http.Request) {
	studentID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	courses, err := h.svc.GetEnrolledCourses(r.Context(), studentID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to fetch enrolled courses")
		return
	}

	responses := make([]CourseResponse, 0, len(courses))
	for i := range courses {
		responses = append(responses, courses[i].ToResponse())
	}

	httpx.JSON(w, http.StatusOK, responses)
}

func (h *CourseHandler) GetCourseDetail(w http.ResponseWriter, r *http.Request) {
	studentID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	courseID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || courseID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid course id")
		return
	}

	detail, err := h.svc.GetCourseWithProgress(r.Context(), courseID, studentID)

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
	studentID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	lessonID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || lessonID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid lesson id")
		return
	}

	var req UpdateLessonProgressRequest
	if !httpx.DecodeAndValidate(w, r, &req) {
		return
	}

	progress, err := h.svc.UpdateLessonProgress(r.Context(), studentID, lessonID, *req.LastSeen, *req.IsCompleted)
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

	httpx.JSON(w, http.StatusOK, progress.ToResponse())
}

func (h *CourseHandler) EnrollStudent(w http.ResponseWriter, r *http.Request) {
	teacherID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	courseID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || courseID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid course id")
		return
	}

	var req EnrollStudentRequest
	if !httpx.DecodeAndValidate(w, r, &req) {
		return
	}

	enrollment, err := h.svc.EnrollStudent(r.Context(), teacherID, courseID, req.Email)
	if err != nil {
		switch {
		case errors.Is(err, ErrCourseNotFound), errors.Is(err, ErrStudentNotFound):
			httpx.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrNotCourseOwner):
			httpx.Error(w, http.StatusForbidden, err.Error())
		default:
			httpx.Error(w, http.StatusInternalServerError, "failed to enroll student")
		}
		return
	}

	httpx.JSON(w, http.StatusCreated, enrollment.ToResponse())
}
