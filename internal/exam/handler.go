package exam

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/jwtauth/v5"
	"github.com/hasanm95/quizpeak/internal/httpx"
	"github.com/hasanm95/quizpeak/internal/middleware"
)

type ExamHandler struct {
	svc ExamServiceInterface
}

func NewExamHandler(svc ExamServiceInterface) *ExamHandler {
	return &ExamHandler{
		svc: svc,
	}
}

func (h *ExamHandler) CreateExam(w http.ResponseWriter, r *http.Request) {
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
		if errors.Is(err, ErrCourseNotFound) {
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "failed to create exam")
		return
	}

	httpx.JSON(w, http.StatusCreated, exam.ToResponse())
}

func (h *ExamHandler) AddQuestion(w http.ResponseWriter, r *http.Request) {
	var req AddQuestionRequest

	if !httpx.DecodeAndValidate(w, r, &req) {
		return
	}

	examID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || examID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid exam id")
		return
	}

	question, err := h.svc.AddQuestion(r.Context(), examID, req.Title, req.Points, req.SortOrder)

	if err != nil {
		if errors.Is(err, ErrExamNotFound) {
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.Error(w, http.StatusBadRequest, "failed to add question")
		return
	}

	httpx.JSON(w, http.StatusCreated, question.ToResponse())
}

func (h *ExamHandler) UpdateExamPublishStatus(w http.ResponseWriter, r *http.Request) {
	examID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || examID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid exam id")
		return
	}

	var req UpdateExamPublishRequest

	if !httpx.DecodeAndValidate(w, r, &req) {
		return
	}

	updatedExam, err := h.svc.SetExamPublishStatus(r.Context(), examID, *req.IsPublished)
	if err != nil {
		if errors.Is(err, ErrExamNotFound) {
			httpx.Error(w, http.StatusNotFound, err.Error())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "failed to update exam")
		return
	}

	httpx.JSON(w, http.StatusOK, updatedExam.ToResponse())
}

func (h *ExamHandler) AddOption(w http.ResponseWriter, r *http.Request) {
	questionID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || questionID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid question id")
		return
	}

	var req CreateOptionRequest
	if !httpx.DecodeAndValidate(w, r, &req) {
		return
	}

	option, err := h.svc.AddOption(r.Context(), questionID, req.OptionText, *req.IsCorrect)
	if err != nil {
		if errors.Is(err, ErrQuestionNotFound) {
			httpx.Error(w, http.StatusNotFound, err.Error())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "failed to add option")
		return
	}

	httpx.JSON(w, http.StatusCreated, option.ToResponse())
}

func (h *ExamHandler) StartExam(w http.ResponseWriter, r *http.Request) {
	studentID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	examID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || examID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid exam id")
		return
	}

	attempt, created, err := h.svc.StartExam(r.Context(), studentID, examID)

	if err != nil {
		switch {
		case errors.Is(err, ErrExamNotFound):
			httpx.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrNotEnrolled), errors.Is(err, ErrExamNotPublished):
			httpx.Error(w, http.StatusForbidden, err.Error())
		case errors.Is(err, ErrExamNotOpenedYet):
			httpx.Error(w, http.StatusBadRequest, err.Error())
		default:
			httpx.Error(w, http.StatusInternalServerError, "failed to start exam")
		}
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}

	httpx.JSON(w, status, attempt.ToResponse())
}

func (h *ExamHandler) SaveAnswer(w http.ResponseWriter, r *http.Request) {
	studentID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	attemptID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || attemptID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid attempt id")
		return
	}

	questionID, err := strconv.ParseInt(chi.URLParam(r, "questionId"), 10, 64)
	if err != nil || questionID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid question id")
		return
	}

	var req SaveAnswerRequest

	if !httpx.DecodeAndValidate(w, r, &req) {
		return
	}

	savedAnswer, err := h.svc.SaveAnswer(r.Context(), studentID, attemptID, questionID, req.SelectedOptionID)

	if err != nil {
		switch {
		case errors.Is(err, ErrAttemptNotFound):
			httpx.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrForbiddenAttempt):
			httpx.Error(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrAttemptAlreadyClosed):
			httpx.Error(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrInvalidQuestionOrOpt):
			httpx.Error(w, http.StatusBadRequest, err.Error())
		default:
			httpx.Error(w, http.StatusInternalServerError, "failed to save attempt")
		}
		return
	}

	httpx.JSON(w, http.StatusCreated, savedAnswer.ToResponse())
}

func (h *ExamHandler) GetActiveAttempt(w http.ResponseWriter, r *http.Request) {
	studentID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	attemptID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || attemptID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid attempt id")
		return
	}

	attemptData, err := h.svc.GetActiveAttempt(r.Context(), attemptID, studentID)
	if err != nil {
		switch {
		case errors.Is(err, ErrAttemptNotFound):
			httpx.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrForbiddenAttempt):
			httpx.Error(w, http.StatusForbidden, err.Error())
		case errors.Is(err, ErrAttemptAlreadyClosed):
			httpx.Error(w, http.StatusBadRequest, err.Error())
		default:
			httpx.Error(w, http.StatusInternalServerError, "failed to load active attempt")
		}
		return
	}

	httpx.JSON(w, http.StatusOK, attemptData)
}

func (h *ExamHandler) SubmitAttempt(w http.ResponseWriter, r *http.Request) {
	studentID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	attemptID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || attemptID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid attempt id")
		return
	}

	_, err = h.svc.SubmitAttempt(r.Context(), studentID, attemptID)

	if err != nil {
		switch {
		case errors.Is(err, ErrAttemptNotFound):
			httpx.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrForbiddenAttempt):
			httpx.Error(w, http.StatusForbidden, err.Error())
		case errors.Is(err, ErrAttemptAlreadyClosed):
			httpx.Error(w, http.StatusConflict, err.Error())
		default:
			httpx.Error(w, http.StatusInternalServerError, "failed to submit attempt")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *ExamHandler) GetAttemptResult(w http.ResponseWriter, r *http.Request) {
	studentID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	attemptID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || attemptID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid attempt id")
		return
	}

	result, err := h.svc.GetAttemptResult(r.Context(), attemptID, studentID)
	if err != nil {
		switch {
		case errors.Is(err, ErrAttemptNotFound):
			httpx.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrForbiddenAttempt):
			httpx.Error(w, http.StatusForbidden, err.Error())
		case errors.Is(err, ErrAttemptNotSubmitted):
			httpx.Error(w, http.StatusBadRequest, err.Error())
		default:
			httpx.Error(w, http.StatusInternalServerError, "failed to load attempt result")
		}
		return
	}

	httpx.JSON(w, http.StatusOK, result)
}

func (h *ExamHandler) GetStudentAttempts(w http.ResponseWriter, r *http.Request) {
	studentID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	attempts, err := h.svc.GetStudentAttempts(r.Context(), studentID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to fetch attempts")
		return
	}

	httpx.JSON(w, http.StatusOK, attempts)
}

func (h *ExamHandler) GetExamResults(w http.ResponseWriter, r *http.Request) {
	teacherID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	examID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || examID <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid exam id")
		return
	}

	results, err := h.svc.GetExamResultsForTeacher(r.Context(), examID, teacherID)
	if err != nil {
		switch {
		case errors.Is(err, ErrExamNotFound):
			httpx.Error(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrNotCourseOwner):
			httpx.Error(w, http.StatusForbidden, err.Error())
		default:
			httpx.Error(w, http.StatusInternalServerError, "failed to fetch exam results")
		}
		return
	}

	httpx.JSON(w, http.StatusOK, results)
}
