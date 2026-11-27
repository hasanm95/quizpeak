package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/hasanm95/quizpeak/internal/service"
)

type Handler struct {
	service service.ServiceInterface
	validate *validator.Validate
}

func NewHandler(s service.ServiceInterface) *Handler {
	return &Handler{
		service: s,	
		validate: validator.New(),
	}
}

func (h *Handler) validateStruct(s interface{}) map[string]string {
	err := h.validate.Struct(s)
	if err == nil {
		return nil
	}

	errs := make(map[string]string)
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		for _, fieldErr := range validationErrs {
			switch fieldErr.Tag() {
			case "required":
				errs[fieldErr.Field()] = "is required"
			case "email":
				errs[fieldErr.Field()] = "must be a valid email address"
			case "min":
				errs[fieldErr.Field()] = fmt.Sprintf("must be at least %s characters", fieldErr.Param())
			case "max":
				errs[fieldErr.Field()] = fmt.Sprintf("must be at most %s characters", fieldErr.Param())
			default:
				errs[fieldErr.Field()] = fmt.Sprintf("failed on %s validation", fieldErr.Tag())
			}
		}
	}
	return errs
}

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}