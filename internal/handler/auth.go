package handler

import (
	"encoding/json"
	"net/http"

	"github.com/hasanm95/quizpeak/internal/model"
	"golang.org/x/crypto/bcrypt"
)


func (h *Handler) SignupHandler(w http.ResponseWriter, r *http.Request){
	var req model.AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" || req.Password == "" {
		http.Error(w, "Invalid email or password", http.StatusBadRequest)
		return
	}

	// Check database, if user already exists
	_, err := h.repo.GetUserByEmail(r.Context(), req.Email)
	if err == nil {
		respondJSON(w, http.StatusConflict, map[string]string{"error": "email already registered"})
		return
	}

	// Hash Password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Failed to process password", http.StatusInternalServerError)
		return
	}

	// Store in db
	user := &model.User{
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
	}

	if err = h.repo.Create(r.Context(), user); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "database error"})
		return
	}
	
	respondJSON(w, http.StatusCreated, user)
}

// func (h *Handler) loginHandler(w http.ResponseWriter, r *http.Request) {
// 	var req AuthRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		http.Error(w, "Invalid request payload", http.StatusBadRequest)
// 		return
// 	}

// 	// TODO: Check db if user exists or not

// 	// Compare password
// }


func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}