package handlers

import (
	"AuraLift/internal/models"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type WorkoutHandler struct {
	service WorkoutService
}

func NewWorkoutHandler(workouts WorkoutService) *WorkoutHandler {
	return &WorkoutHandler{
		service: workouts,
	}
}

type WorkoutService interface {
	// Templates
	CreateTemplateWorkout(ctx context.Context, userID int64, title string) (int64, error)
	AddTemplateWorkoutExercise(ctx context.Context, templateID, exerciseID int64, order int) (int64, error)
	AddTemplateWorkoutSet(ctx context.Context, templateExerciseID int64, reps int, weight float64, order int) (int64, error)
	GetTemplate(ctx context.Context, templateID, userID int64) (*models.WorkoutTemplate, error)
	GetTemplates(ctx context.Context, userID int64) ([]*models.WorkoutTemplate, error)
	DeleteTemplate(ctx context.Context, templateID, userID int64) error

	// Workouts
	CreateWorkout(ctx context.Context, userID int64, templateID *int64, title string) (int64, error)
	AddWorkoutExercise(ctx context.Context, workoutID, exerciseID int64, order int) (int64, error)
	AddWorkoutSet(ctx context.Context, workoutExerciseID int64, reps int, weight float64, order int) (int64, error)
	UpdateWorkoutSet(ctx context.Context, setID int64, reps int, weight float64, isCompleted bool) error
	DeleteWorkoutSet(ctx context.Context, setID, userID int64) error
	FinishWorkout(ctx context.Context, workoutID, userID int64) error
	GetWorkout(ctx context.Context, workoutID, userID int64) (*models.Workout, error)
	GetWorkouts(ctx context.Context, userID int64) ([]*models.Workout, error)
	DeleteWorkout(ctx context.Context, workoutID, userID int64) error
}

type CreateTemplateRequest struct {
	Title string `json:"title" validate:"required,min=1,max=100"`
}

type AddTemplateExerciseRequest struct {
	ExerciseID int64 `json:"exercise_id" validate:"required,gt=0"`
	Order      int   `json:"order" validate:"required,gte=0"`
}

type AddTemplateSetRequest struct {
	Reps   int     `json:"reps" validate:"required,gt=0"`
	Weight float64 `json:"weight" validate:"required,gte=0"`
	Order  int     `json:"order" validate:"required,gte=0"`
}

type CreateWorkoutRequest struct {
	TemplateID *int64 `json:"template_id"`
	Title      string `json:"title" validate:"required,min=1,max=100"`
}

type AddWorkoutExerciseRequest struct {
	ExerciseID int64 `json:"exercise_id" validate:"required,gt=0"`
	Order      int   `json:"order" validate:"required,gte=0"`
}

type AddWorkoutSetRequest struct {
	Reps   int     `json:"reps" validate:"required,gt=0"`
	Weight float64 `json:"weight" validate:"required,gte=0"`
	Order  int     `json:"order" validate:"required,gte=0"`
}

type UpdateSetRequest struct {
	Reps        int     `json:"reps" validate:"required,gt=0"`
	Weight      float64 `json:"weight" validate:"required,gte=0"`
	IsCompleted bool    `json:"is_completed"`
}

func (h *WorkoutHandler) CreateTemplate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := getSsoUserID(r, w)
		if userID == 0 {
			return
		}

		req := CreateTemplateRequest{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if err := validate.Struct(&req); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}

		id, err := h.service.CreateTemplateWorkout(r.Context(), userID, req.Title)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusCreated, map[string]any{"id": id})
	}
}

func (h *WorkoutHandler) AddTemplateExercise() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//userID := r.Context().Value("sso_user_id").(int64)
		templateID, err := parseIDParam(r, "template_id")
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid template_id")
			return
		}

		req := AddTemplateExerciseRequest{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if err := validate.Struct(&req); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}

		id, err := h.service.AddTemplateWorkoutExercise(r.Context(), templateID, req.ExerciseID, req.Order)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusCreated, map[string]any{"id": id})
	}
}

func (h *WorkoutHandler) AddTemplateSet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//userID := r.Context().Value("sso_user_id").(int64)
		templateExerciseID, err := parseIDParam(r, "exercise_id")
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid exercise_id")
			return
		}

		req := AddTemplateSetRequest{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if err := validate.Struct(&req); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}

		id, err := h.service.AddTemplateWorkoutSet(r.Context(), templateExerciseID, req.Reps, req.Weight, req.Order)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusCreated, map[string]any{"id": id})
	}
}

func (h *WorkoutHandler) GetTemplate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := getSsoUserID(r, w)
		if userID == 0 {
			return
		}
		
		templateID, err := parseIDParam(r, "template_id")
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid template_id")
			return
		}

		tpl, err := h.service.GetTemplate(r.Context(), templateID, userID)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusOK, tpl)
	}
}

func (h *WorkoutHandler) GetTemplates() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := getSsoUserID(r, w)
		if userID == 0 {
			return
		}
		
		templates, err := h.service.GetTemplates(r.Context(), userID)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusOK, map[string]any{"templates": templates})
	}
}

func (h *WorkoutHandler) DeleteTemplate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := getSsoUserID(r, w)
		if userID == 0 {
			return
		}
		
		templateID, err := parseIDParam(r, "template_id")
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid template_id")
			return
		}

		if err := h.service.DeleteTemplate(r.Context(), templateID, userID); err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusOK, map[string]string{})
	}
}

func (h *WorkoutHandler) CreateWorkout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := getSsoUserID(r, w)
		if userID == 0 {
			return
		}
		
		req := CreateWorkoutRequest{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if err := validate.Struct(&req); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}

		id, err := h.service.CreateWorkout(r.Context(), userID, req.TemplateID, req.Title)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusCreated, map[string]any{"id": id})
	}
}

func (h *WorkoutHandler) AddWorkoutExercise() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//userID := r.Context().Value("sso_user_id").(int64)
		workoutID, err := parseIDParam(r, "workout_id")
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid workout_id")
			return
		}

		req := AddWorkoutExerciseRequest{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if err := validate.Struct(&req); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}

		id, err := h.service.AddWorkoutExercise(r.Context(), workoutID, req.ExerciseID, req.Order)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusCreated, map[string]any{"id": id})
	}
}

func (h *WorkoutHandler) AddWorkoutSet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//userID := r.Context().Value("sso_user_id").(int64)
		workoutExerciseID, err := parseIDParam(r, "exercise_id")
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid exercise_id")
			return
		}

		req := AddWorkoutSetRequest{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if err := validate.Struct(&req); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}

		id, err := h.service.AddWorkoutSet(r.Context(), workoutExerciseID, req.Reps, req.Weight, req.Order)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusCreated, map[string]any{"id": id})
	}
}

func (h *WorkoutHandler) UpdateSet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//userID := r.Context().Value("sso_user_id").(int64)
		setID, err := parseIDParam(r, "set_id")
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid set_id")
			return
		}

		req := UpdateSetRequest{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if err := validate.Struct(&req); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}

		if err := h.service.UpdateWorkoutSet(r.Context(), setID, req.Reps, req.Weight, req.IsCompleted); err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusOK, map[string]any{"updated": true})
	}
}

func (h *WorkoutHandler) DeleteSet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := getSsoUserID(r, w)
		if userID == 0 {
			return
		}
		
		setID, err := parseIDParam(r, "set_id")
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid set_id")
			return
		}

		if err := h.service.DeleteWorkoutSet(r.Context(), setID, userID); err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusOK, map[string]string{})
	}
}

func (h *WorkoutHandler) FinishWorkout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := getSsoUserID(r, w)
		if userID == 0 {
			return
		}
		
		workoutID, err := parseIDParam(r, "workout_id")
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid workout_id")
			return
		}

		if err := h.service.FinishWorkout(r.Context(), workoutID, userID); err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusOK, map[string]any{"finished": true})
	}
}

func (h *WorkoutHandler) GetWorkout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := getSsoUserID(r, w)
		if userID == 0 {
			return
		}
		
		workoutID, err := parseIDParam(r, "workout_id")
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid workout_id")
			return
		}

		workout, err := h.service.GetWorkout(r.Context(), workoutID, userID)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusOK, workout)
	}
}

func (h *WorkoutHandler) GetWorkouts() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := getSsoUserID(r, w)
		if userID == 0 {
			return
		}

		workouts, err := h.service.GetWorkouts(r.Context(), userID)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusOK, map[string]any{"workouts": workouts})
	}
}

func (h *WorkoutHandler) DeleteWorkout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := getSsoUserID(r, w)
		if userID == 0 {
			return
		}
		
		workoutID, err := parseIDParam(r, "workout_id")
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid workout_id")
			return
		}

		if err := h.service.DeleteWorkout(r.Context(), workoutID, userID); err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusOK, map[string]string{})
	}
}

func parseIDParam(r *http.Request, key string) (int64, error) {
	idStr := r.PathValue(key)
	if idStr == "" {
		return 0, fmt.Errorf("missing %s", key)
	}
	return strconv.ParseInt(idStr, 10, 64)
}
