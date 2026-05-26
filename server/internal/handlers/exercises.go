package handlers

import (
	"AuraLift/internal/models"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type ExercisesHandler struct {
	exercises ExercisesService
}

func NewExercisesHandler(exercises ExercisesService) *ExercisesHandler {
	return &ExercisesHandler{
		exercises: exercises,
	}
}

type ExercisesService interface {
	Exercises(ctx context.Context) ([]models.Exercise, error)
	ExerciseByID(ctx context.Context, eid int64) (*models.Exercise, error)
	ExercisesByMuscle(ctx context.Context, muscle string) ([]models.Exercise, error)
	ExercisesByMuscleGroup(ctx context.Context, muscleGroup string) ([]models.Exercise, error)
}

var validMuscleGroups = map[string][]string{
	"chest":     {"pectorals"},
	"shoulders": {"front_delts", "side_delts", "rear_delts"},
	"arms":      {"triceps", "biceps", "forearms"},
	"back":      {"lats", "rhomboids", "traps", "spinal_erectors", "lower_back"},
	"legs":      {"quads", "tibialis_anterior", "hamstrings", "glutes", "calves", "adductors", "abductors"},
	"core":      {"abs", "obliques", "transverse_abdominis"},
}

var validMuscles = func() map[string]bool {
	m := make(map[string]bool)
	for _, muscles := range validMuscleGroups {
		for _, muscle := range muscles {
			m[muscle] = true
		}
	}
	return m
}()

func isValidMuscle(muscle string) bool {
	return validMuscles[strings.ToLower(muscle)]
}

func isValidMuscleGroup(group string) bool {
	_, ok := validMuscleGroups[strings.ToLower(group)]
	return ok
}

// TODO: add map errros

// GET /exercises
func (h *ExercisesHandler) GetAll() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		exercises, err := h.exercises.Exercises(r.Context())
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		if exercises == nil {
			exercises = []models.Exercise{}
		}
		responseJSON(w, http.StatusOK, exercises)
	}
}

// GET /exercises/{id}
func (h *ExercisesHandler) GetByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idParam := r.PathValue("id")
		if idParam == "" {
			respondError(w, http.StatusBadRequest, "missing exercise id")
			return
		}

		eid, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil || eid <= 0 {
			respondError(w, http.StatusBadRequest, "invalid exercise id: must be positive integer")
			return
		}

		exercise, err := h.exercises.ExerciseByID(r.Context(), eid)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		responseJSON(w, http.StatusOK, exercise)
	}
}

// GET /exercises/muscle?muscle=pectorals
func (h *ExercisesHandler) GetByMuscle() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		muscle := r.URL.Query().Get("muscle")
		if muscle == "" {
			respondError(w, http.StatusBadRequest, "missing required parameter: muscle")
			return
		}

		muscle = strings.ToLower(strings.TrimSpace(muscle))
		if !isValidMuscle(muscle) {
			respondError(w, http.StatusBadRequest, fmt.Sprintf(
				"invalid muscle '%s'. Valid muscles: %v",
				muscle, getSortedMuscles(),
			))
			return
		}

		exercises, err := h.exercises.ExercisesByMuscle(r.Context(), muscle)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		if exercises == nil {
			exercises = []models.Exercise{}
		}
		responseJSON(w, http.StatusOK, exercises)
	}
}

// GET /exercises/group?muscle_group=chest
func (h *ExercisesHandler) GetByMuscleGroup() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		muscleGroup := r.URL.Query().Get("muscle_group")
		if muscleGroup == "" {
			respondError(w, http.StatusBadRequest, "missing required parameter: muscle_group")
			return
		}

		muscleGroup = strings.ToLower(strings.TrimSpace(muscleGroup))
		if !isValidMuscleGroup(muscleGroup) {
			respondError(w, http.StatusBadRequest, fmt.Sprintf(
				"invalid muscle_group '%s'. Valid groups: %v",
				muscleGroup, getSortedMuscleGroups(),
			))
			return
		}

		exercises, err := h.exercises.ExercisesByMuscleGroup(r.Context(), muscleGroup)
		if err != nil {
			status, msg := MapErrors(err)
			respondError(w, status, msg)
			return
		}

		if exercises == nil {
			exercises = []models.Exercise{}
		}
		responseJSON(w, http.StatusOK, exercises)
	}
}

func getSortedMuscles() []string {
	muscles := make([]string, 0, len(validMuscles))
	for m := range validMuscles {
		muscles = append(muscles, m)
	}
	return muscles
}

func getSortedMuscleGroups() []string {
	groups := make([]string, 0, len(validMuscleGroups))
	for g := range validMuscleGroups {
		groups = append(groups, g)
	}
	return groups
}
