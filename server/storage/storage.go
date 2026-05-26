package storage

import "errors"

var (
	ErrUserExists   = errors.New("user already exists")
	ErrUserNotFound = errors.New("user not found")
	ErrTokenNotFound = errors.New("token not found")
	ErrInvalidGoal = errors.New("goal is invalid. must be mass, cut or maintain")
	ErrExercisesNotFound = errors.New("exercises not found")
)
