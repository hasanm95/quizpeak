package handler

import (
	"errors"
	"net/http"

	"github.com/hasanm95/quizpeak/internal/model"
	"github.com/hasanm95/quizpeak/internal/service"
)


func (h *Handler) Signup(w http.ResponseWriter, r *http.Request) {
	var req model.AuthRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}


	user, err := h.service.Signup(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrUserAlreadyExists) {
			respondJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create user"})
		return
	}

	respondJSON(w, http.StatusCreated, user)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.AuthRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}

	token, err := h.service.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			respondJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
			return
		}
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "login failed"})
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"access_token": token})
}
