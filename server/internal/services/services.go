package services

import "errors"

var (
	ErrUserExists         = errors.New("user already exists")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrBadRequest         = errors.New("bad request")
	ErrAppNotFound        = errors.New("app not found")
	ErrInvalidGoal        = errors.New("invalid goal")
)
