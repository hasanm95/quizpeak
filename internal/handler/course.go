package handler

import (
	"net/http"

	"github.com/hasanm95/quizpeak/internal/model"
)

func (h *Handler) CreateCourse(w http.ResponseWriter, r *http.Request)  {
	var req model.CreateCourseRequest

	if !h.decodeAndValidate(w,r, &req) {
		return
	}

	course, err := h.service.CreateCourse(r.Context(), req.Title)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create course"})
	}

	respondJSON(w, http.StatusCreated, course)
}