package exercises

import (
	"AuraLift/internal/lib/logger/sl"
	"AuraLift/internal/models"
	"AuraLift/storage"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

var (
	ErrExercisesNotFound = errors.New("exercises not found")
)

type Storage interface {
	ExercisesProvider
}

type ExercisesProvider interface {
	GetExercises(ctx context.Context) ([]models.Exercise, error)
	GetExerciseByID(ctx context.Context, eid int64) (*models.Exercise, error)
	GetExercisesByMuscle(ctx context.Context, muscle string) ([]models.Exercise, error)
	GetExercisesByMuscleGroup(ctx context.Context, muscleGroup string) ([]models.Exercise, error)
}

type Exercises struct {
	log     *slog.Logger
	storage Storage
}

func New(log *slog.Logger, storage Storage) *Exercises {
	return &Exercises{
		log:     log,
		storage: storage,
	}
}

func (e *Exercises) Exercises(ctx context.Context) ([]models.Exercise, error) {
	const op = "auth.Exercises"

	res, err := e.storage.GetExercises(ctx)
	if err != nil {
		e.log.Warn("error postgres GetExercises", sl.Err(err))
		return []models.Exercise{}, fmt.Errorf("%s: %w", op, err)
	}

	return res, err
}

func (e *Exercises) ExerciseByID(ctx context.Context, eid int64) (*models.Exercise, error) {
	const op = "auth.ExerciseByID"

	exc, err := e.storage.GetExerciseByID(ctx, eid)
	if err != nil {
		if errors.Is(err, storage.ErrExercisesNotFound) {
			return nil, fmt.Errorf("%s: %w", op, ErrExercisesNotFound)
		}

		e.log.Warn("error posgres ExerciseByID", sl.Err(err))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return exc, nil
}

func (e *Exercises) ExercisesByMuscle(ctx context.Context, muscle string) ([]models.Exercise, error) {
	const op = "auth.ExercisesByMuscle"

	res, err := e.storage.GetExercisesByMuscle(ctx, muscle)
	if err != nil {
		if errors.Is(err, storage.ErrExercisesNotFound) {
			return nil, fmt.Errorf("%s: %w", op, ErrExercisesNotFound)
		}

		e.log.Warn("error postgres GetExercises", sl.Err(err))
		return []models.Exercise{}, fmt.Errorf("%s: %w", op, err)
	}

	return res, err
}

func (e *Exercises) ExercisesByMuscleGroup(ctx context.Context, muscleGroup string) ([]models.Exercise, error) {
	const op = "auth.ExercisesByMuscleGroup"

	res, err := e.storage.GetExercisesByMuscleGroup(ctx, muscleGroup)
	if err != nil {
		if errors.Is(err, storage.ErrExercisesNotFound) {
			return nil, fmt.Errorf("%s: %w", op, ErrExercisesNotFound)
		}

		e.log.Warn("error postgres GetExercises", sl.Err(err))
		return []models.Exercise{}, fmt.Errorf("%s: %w", op, err)
	}

	return res, err
}
