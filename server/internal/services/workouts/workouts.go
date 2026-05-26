package workouts

import (
	"AuraLift/internal/lib/logger/sl"
	"AuraLift/internal/models"
	"context"
	"fmt"
	"log/slog"
)

type Storage interface {
	WorkoutProvider
}

type WorkoutProvider interface {
	// Templates
	CreateTemplate(ctx context.Context, userID int64, title string) (int64, error)
	AddTemplateExercise(ctx context.Context, templateID, exerciseID int64, order int) (int64, error)
	AddTemplateSet(ctx context.Context, templateExerciseID int64, reps int, weight float64, order int) (int64, error)
	GetTemplate(ctx context.Context, templateID, userID int64) (*models.WorkoutTemplate, error)
	GetTemplates(ctx context.Context, userID int64) ([]*models.WorkoutTemplate, error)
	DeleteTemplate(ctx context.Context, templateID, userID int64) error

	// Workouts
	CreateWorkout(ctx context.Context, userID int64, templateID *int64, title string) (int64, error)
	AddExercise(ctx context.Context, workoutID, exerciseID int64, order int) (int64, error)
	AddSet(ctx context.Context, workoutExerciseID int64, reps int, weight float64, order int) (int64, error)
	UpdateSet(ctx context.Context, setID int64, reps int, weight float64, isCompleted bool) error
	DeleteSet(ctx context.Context, setID, userID int64) error
	FinishWorkout(ctx context.Context, workoutID, userID int64) error
	GetWorkout(ctx context.Context, workoutID, userID int64) (*models.Workout, error)
	GetWorkouts(ctx context.Context, userID int64) ([]*models.Workout, error)
	DeleteWorkout(ctx context.Context, workoutID, userID int64) error
}

type WorkoutService struct {
	storage Storage
	log     *slog.Logger
}

func New(log *slog.Logger, storage Storage) *WorkoutService {
	return &WorkoutService{
		storage: storage,
		log:     log,
	}
}

func (w *WorkoutService) CreateTemplateWorkout(ctx context.Context, userID int64, title string) (int64, error) {
	const op = "workout.CreateTemplate"
	log := w.log.With("op", op)

	tid, err := w.storage.CreateTemplate(ctx, userID, title)
	if err != nil {
		log.Warn("storage CreateTemplate error", sl.Err(err))
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return tid, nil
}

func (w *WorkoutService) AddTemplateWorkoutExercise(ctx context.Context, templateID, exerciseID int64, order int) (int64, error) {
	const op = "workout.AddTemplateExercise"
	log := w.log.With("op", op)

	eid, err := w.storage.AddTemplateExercise(ctx, templateID, exerciseID, order)
	if err != nil {
		log.Warn("storage AddTemplateExercise errror", sl.Err(err))
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return eid, nil
}

func (w *WorkoutService) AddTemplateWorkoutSet(ctx context.Context, templateExerciseID int64, reps int, weight float64, order int) (int64, error) {
	const op = "workout.AddTemplateSet"
	log := w.log.With("op", op)

	sid, err := w.storage.AddTemplateSet(ctx, templateExerciseID, reps, weight, order)
	if err != nil {
		log.Warn("storage AddTemplateSet errror", sl.Err(err))
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return sid, nil
}

func (w *WorkoutService) GetTemplate(ctx context.Context, templateID, userID int64) (*models.WorkoutTemplate, error) {
	const op = "workout.GetTemplate"
	log := w.log.With("op", op)

	workout, err := w.storage.GetTemplate(ctx, templateID, userID)
	if err != nil {
		log.Warn("storage GetTemplate errror", sl.Err(err))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return workout, nil
}

func (w *WorkoutService) GetTemplates(ctx context.Context, userID int64) ([]*models.WorkoutTemplate, error) {
	const op = "workout.GetTemplates"
	log := w.log.With("op", op)

	templates, err := w.storage.GetTemplates(ctx, userID)
	if err != nil {
		log.Warn("storage GetTemplates error", sl.Err(err))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return templates, nil
}

func (w *WorkoutService) DeleteTemplate(ctx context.Context, templateID, userID int64) error {
	const op = "workout.DeleteTemplate"
	log := w.log.With("op", op)

	if err := w.storage.DeleteTemplate(ctx, templateID, userID); err != nil {
		log.Warn("storage DeleteTemplate error", sl.Err(err))
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (w *WorkoutService) CreateWorkout(ctx context.Context, userID int64, templateID *int64, title string) (int64, error) {
	const op = "workout.CreateWorkout"
	log := w.log.With("op", op)

	id, err := w.storage.CreateWorkout(ctx, userID, templateID, title)
	if err != nil {
		log.Warn("storage CreateWorkout error", sl.Err(err))
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (w *WorkoutService) AddWorkoutExercise(ctx context.Context, workoutID, exerciseID int64, order int) (int64, error) {
	const op = "workout.AddWorkoutExercise"
	log := w.log.With("op", op)

	id, err := w.storage.AddExercise(ctx, workoutID, exerciseID, order)
	if err != nil {
		log.Warn("storage AddExercise error", sl.Err(err))
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (w *WorkoutService) AddWorkoutSet(ctx context.Context, workoutExerciseID int64, reps int, weight float64, order int) (int64, error) {
	const op = "workout.AddWorkoutSet"
	log := w.log.With("op", op)

	id, err := w.storage.AddSet(ctx, workoutExerciseID, reps, weight, order)
	if err != nil {
		log.Warn("storage AddSet error", sl.Err(err))
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (w *WorkoutService) UpdateWorkoutSet(ctx context.Context, setID int64, reps int, weight float64, isCompleted bool) error {
	const op = "workout.UpdateWorkoutSet"
	log := w.log.With("op", op)

	if err := w.storage.UpdateSet(ctx, setID, reps, weight, isCompleted); err != nil {
		log.Warn("storage UpdateSet error", sl.Err(err))
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (w *WorkoutService) DeleteWorkoutSet(ctx context.Context, setID, userID int64) error {
	const op = "workout.DeleteWorkoutSet"
	log := w.log.With("op", op)

	if err := w.storage.DeleteSet(ctx, setID, userID); err != nil {
		log.Warn("storage DeleteSet error", sl.Err(err))
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (w *WorkoutService) FinishWorkout(ctx context.Context, workoutID, userID int64) error {
	const op = "workout.FinishWorkout"
	log := w.log.With("op", op)

	if err := w.storage.FinishWorkout(ctx, workoutID, userID); err != nil {
		log.Warn("storage FinishWorkout error", sl.Err(err))
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (w *WorkoutService) GetWorkout(ctx context.Context, workoutID, userID int64) (*models.Workout, error) {
	const op = "workout.GetWorkout"
	log := w.log.With("op", op)

	workout, err := w.storage.GetWorkout(ctx, workoutID, userID)
	if err != nil {
		log.Warn("storage GetWorkout error", sl.Err(err))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return workout, nil
}

func (w *WorkoutService) GetWorkouts(ctx context.Context, userID int64) ([]*models.Workout, error) {
	const op = "workout.GetWorkouts"
	log := w.log.With("op", op)

	workouts, err := w.storage.GetWorkouts(ctx, userID)
	if err != nil {
		log.Warn("storage GetWorkouts error", sl.Err(err))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return workouts, nil
}

func (w *WorkoutService) DeleteWorkout(ctx context.Context, workoutID, userID int64) error {
	const op = "workout.DeleteWorkout"
	log := w.log.With("op", op)

	if err := w.storage.DeleteWorkout(ctx, workoutID, userID); err != nil {
		log.Warn("storage DeleteWorkout error", sl.Err(err))
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
