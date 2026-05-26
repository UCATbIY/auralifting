package handlers

import (
	"AuraLift/internal/services"
	"errors"
	"net/http"
)

func MapErrors(err error) (int, string) {
	if err == nil {
		return 200, "OK"
	}

	switch {
	case errors.Is(err, services.ErrUserExists):
		return http.StatusConflict, "User already exists"
	case errors.Is(err, services.ErrUserNotFound):
		return http.StatusNotFound, "User not found"
	case errors.Is(err, services.ErrInvalidCredentials):
		return http.StatusUnauthorized, "Invalid credentials"
	case errors.Is(err, services.ErrBadRequest):
		return http.StatusBadRequest, "Bad Request"
	case errors.Is(err, services.ErrInvalidGoal):
		return http.StatusBadRequest, "Invalid goal"
	default:
		return http.StatusInternalServerError, "Internal server error"
	}
}
