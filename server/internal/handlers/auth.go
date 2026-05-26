package handlers

import (
	"AuraLift/internal/models"
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-playground/validator/v10"
)

type AuthHandler struct {
	auth AuthService
}

func NewAuthHandler(auth AuthService) *AuthHandler {
	return &AuthHandler{
		auth: auth,
	}
}

type AuthService interface {
	RegisterUser(ctx context.Context, username, email, password, city, gym, goal, sex, contact, avatarURL string, constraints []string, weight, height, daysAWeek, experience, acitivityLevel, age int64) (int64, error)
	Login(ctx context.Context, userIdentifier models.UserIdentifier, password string) (accessToken, refreshToken string, err error)
	Logout(ctx context.Context, refreshToken string) error
	Refresh(ctx context.Context, refresh string) (accessToken, refreshToken string, err error)
	DeleteUser(ctx context.Context, userID int64) error
	GetUserBySSOID(ctx context.Context, ssoUserID int64) (*models.User, error)
	UpdateProfile(ctx context.Context, req models.UpdateProfileRequest, ssoUserID int64) error
}

var validate = validator.New()

type RegisterRequest struct {
	Email         string   `json:"email" validate:"required,email"`
	Username      string   `json:"username" validate:"required,min=3,max=30"`
	Password      string   `json:"password" validate:"required,min=8"`
	City          string   `json:"city" validate:"required"`
	Gym           string   `json:"gym" validate:"required"`
	DaysAWeek     int64    `json:"days_a_week" validate:"required"`
	Experience    int64    `json:"experience" validate:"required"`
	Weight        int64    `json:"weight" validate:"required,gt=0"`
	Height        int64    `json:"height" validate:"required,gt=0"`
	Goal          string   `json:"goal" validate:"required"`
	Constraints   []string `json:"constraints" validate:"required,dive,required"`
	Sex           string   `json:"sex" validate:"required"`
	Age           int64   `json:"age" validate:"required"`
	ActivityLevel int64    `json:"activity_level" validate:"required"`
	Contact       string   `json:"contact" validate:"required"`
	AvatarURL     string   `json:"avatar_url" validate:"required,url"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required_without=Username,email"`
	Username string `json:"username" validate:"required_without=Email,min=3"`
	Password string `json:"password" validate:"required"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

func (a *AuthHandler) Register() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req := RegisterRequest{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if err := validate.Struct(&req); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}

		uid, err := a.auth.RegisterUser(r.Context(), req.Username, req.Email, req.Password, req.City, req.Gym, req.Goal, req.Sex, req.Contact, req.AvatarURL, req.Constraints, req.Weight, req.Height, req.DaysAWeek, req.Experience, req.ActivityLevel, req.Age)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusCreated, map[string]any{"uid": uid})
	}
}

func (a *AuthHandler) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req := LoginRequest{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if err := validate.Struct(&req); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}

		var identifier models.UserIdentifier
		switch {
		case req.Email != "":
			identifier = models.EmailIdentifier(req.Email)
		case req.Username != "":
			identifier = models.UsernameIdentifier(req.Username)
		default:
			respondError(w, http.StatusBadRequest, "missing email or username")
			return
		}

		access, refresh, err := a.auth.Login(r.Context(), identifier, req.Password)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		refreshTokenCookie := &http.Cookie{
			Name:     "refresh_token",
			Value:    refresh,
			HttpOnly: true,
			Secure:   true,
			Path:     "/",
		}

		http.SetCookie(w, refreshTokenCookie)

		responseJSON(w, http.StatusOK, map[string]any{"access_token": access})
	}
}

func (a *AuthHandler) Logout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req := LogoutRequest{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if err := validate.Struct(&req); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}

		if err := a.auth.Logout(r.Context(), req.RefreshToken); err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusOK, map[string]string{})
	}
}

func (a *AuthHandler) DeleteUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid := getSsoUserID(r, w)
		if uid == 0 {
			return
		}

		if err := a.auth.DeleteUser(r.Context(), uid); err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusOK, map[string]string{})
	}
}

func (a *AuthHandler) Refresh() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("refresh_token")
		if err != nil {
			respondError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		access, refresh, err := a.auth.Refresh(r.Context(), cookie.Value)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		refreshTokenCookie := &http.Cookie{
			Name:     "refresh_token",
			Value:    refresh,
			HttpOnly: true,
			Secure:   true,
			Path:     "/",
		}
		http.SetCookie(w, refreshTokenCookie)

		responseJSON(w, http.StatusOK, map[string]any{"access_token": access})
	}
}

func (a *AuthHandler) ProfileWhoAmI() http.HandlerFunc { //TODO: rename ProfileMe or MyProfile
	return func(w http.ResponseWriter, r *http.Request) {
		uid := getSsoUserID(r, w)
		if uid == 0 {
			return
		}

		usr, err := a.auth.GetUserBySSOID(r.Context(), uid)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusOK, map[string]any{
			"id":             usr.ID,
			"sso_user_id":    usr.SSOUserID,
			"username":       usr.Username,
			"city":           usr.City,
			"gym":            usr.Gym,
			"days_a_week":    usr.DaysAWeek,
			"experinece":     usr.Experience,
			"weight":         usr.Weight,
			"height":         usr.Height,
			"goal":           usr.Goal,
			"constraints":    usr.Constraints,
			"sex":            usr.Sex,
			"age":            usr.Age,
			"activity_level": usr.ActivityLevel,
			"contact":        usr.Contact,
			"avatar_url":     usr.AvatarURL,
		})
	}
}

func (a *AuthHandler) UpdateProfile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid := getSsoUserID(r, w)
		if uid == 0 {
			return
		}

		req := models.UpdateProfileRequest{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if err := a.auth.UpdateProfile(r.Context(), req, uid); err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusOK, map[string]any{"updated": true})
	}
}
