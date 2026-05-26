package auth

import (
	authgrpc "AuraLift/internal/grpc/auth"
	"AuraLift/internal/lib/logger/sl"
	"AuraLift/internal/models"
	"AuraLift/internal/services"
	"AuraLift/storage"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

type AuthGrpc interface {
	Register(ctx context.Context, email, username, password string) (int64, error) // Register user in sso
	Login(ctx context.Context, userIdentifier models.UserIdentifier, password string) (accessToken, refreshToken string, err error)
	Logout(ctx context.Context, refreshToken string) error
	Refresh(ctx context.Context, refreshToken string) (accessToken string, err error)
	UpdateRefreshToken(ctx context.Context, oldRefresh string) (refreshToken string, err error)
	DeleteUser(ctx context.Context, userIdentifier models.UserIdentifier) error
}

type Storage interface {
	UserProvider
}

type UserProvider interface {
	SaveUser(ctx context.Context, ssoUserID int64, username, city, gym, goal, sex, contact, avatarURL string, constraints []string, weight, height, daysAWeek, experience, activityLevel, age int64) (int64, error) //TODO: avatar_URL
	DeleteUser(ctx context.Context, ssoUserID int64) error
	GetUserBySSOID(ctx context.Context, ssoUserID int64) (*models.User, error)
	UpdateProfile(ctx context.Context, req models.UpdateProfileRequest, ssoUserID int64) error
}

type Auth struct {
	log      *slog.Logger
	storage  Storage
	authGRPC AuthGrpc
}

func New(log *slog.Logger, storage Storage, auth AuthGrpc) *Auth {
	return &Auth{
		log:      log,
		storage:  storage,
		authGRPC: auth,
	}
}

// На фронте нужно решить как сделать так чтобы правильно отображать качалку (в плане список достоверных залов) TODO
// Contact is Username from TG
func (a *Auth) RegisterUser(ctx context.Context, username, email, password, city, gym, goal, sex, contact, avatarURL string, constraints []string, weight, height, daysAWeek, experience, acitivityLevel, age int64) (int64, error) {
	const op = "auth.RegisterUser"
	log := a.log.With("op", op)
	log.Info("trying to register user")

	ssoUserID, err := a.authGRPC.Register(ctx, email, username, password)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	uid, err := a.storage.SaveUser(ctx, ssoUserID, username, city, gym, goal, sex, contact, avatarURL, constraints, weight, height, daysAWeek, experience, acitivityLevel, age)
	if err != nil {
		if err := a.authGRPC.DeleteUser(ctx, models.IDIdentifier(ssoUserID)); err != nil {
			return 0, fmt.Errorf("%s: %w", op, err)
		}

		if errors.Is(err, storage.ErrUserExists) {
			log.Warn("user exists in local storage")
			return 0, fmt.Errorf("%s: %w", op, services.ErrUserExists)
		}
		if errors.Is(err, storage.ErrInvalidGoal) {
			return 0, fmt.Errorf("%s: %w", op, services.ErrInvalidGoal)
		}

		log.Warn("postgres save user failed", sl.Err(err))
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return uid, nil
}

func (a *Auth) Login(ctx context.Context, userIdentifier models.UserIdentifier, password string) (accessToken, refreshToken string, err error) {
	const op = "auth.Login"
	log := a.log.With("op", op)
	log.Info("trying to login")

	accessToken, refreshToken, err = a.authGRPC.Login(ctx, userIdentifier, password)
	if err != nil {
		if errors.Is(err, authgrpc.ErrUserNotFound) {
			return "", "", fmt.Errorf("%s: %w", op, services.ErrUserNotFound)
		}
		if errors.Is(err, authgrpc.ErrInvalidCredentials) {
			return "", "", fmt.Errorf("%s: %w", op, services.ErrInvalidCredentials)
		}

		log.Warn("grpc login request failed", sl.Err(err))
		return "", "", fmt.Errorf("%s: %w", op, err)
	}

	return accessToken, refreshToken, err
}

func (a *Auth) Logout(ctx context.Context, refreshToken string) error {
	const op = "auth.Logout"
	log := a.log.With("op", op)
	log.Info("trying to logout")

	if err := a.authGRPC.Logout(ctx, refreshToken); err != nil {
		log.Warn("grpc logout request failed", sl.Err(err))
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (a *Auth) RefreshTokens(ctx context.Context, access, refresh string) (accessToken, refreshToken string, err error) {
	const op = "auth.RefreshTokens"
	log := a.log.With("op", op)

	accessToken, err = a.authGRPC.Refresh(ctx, refresh)
	if err != nil {
		log.Warn("grpc UpdateToken req failed", sl.Err(err))
		return "", "", fmt.Errorf("%s: %w", op, err)
	}

	//TODO: Retry
	refreshToken, err = a.authGRPC.UpdateRefreshToken(ctx, refresh)
	if err != nil {
		log.Warn("grpc UpdateRefreshToken req failed", sl.Err(err))
		return "", "", fmt.Errorf("%s: %w", op, err)
	}

	return accessToken, refreshToken, nil
}

func (a *Auth) DeleteUser(ctx context.Context, userID int64) error { // IT'S SSO SERVER USERID
	const op = "auth.DeleteUser"
	log := a.log.With("op", op)

	if err := a.storage.DeleteUser(ctx, userID); err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			return fmt.Errorf("%s: %w", op, services.ErrUserNotFound)
		}
		log.Warn("storage DeleteUser error", sl.Err(err))
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := a.authGRPC.DeleteUser(ctx, models.IDIdentifier(userID)); err != nil {
		if errors.Is(err, authgrpc.ErrUserNotFound) {
			return fmt.Errorf("%s: %w", op, services.ErrUserNotFound)
		}
		log.Warn("sso grpc DeleteUser error", sl.Err(err))
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (a *Auth) GetUserBySSOID(ctx context.Context, ssoUserID int64) (*models.User, error) {
	const op = "auth.GetUserFromSSOID"
	log := a.log.With("op", op)

	usr, err := a.storage.GetUserBySSOID(ctx, ssoUserID)
	if err != nil {
		log.Warn("Find User By SSOID error", sl.Err(err))
		if errors.Is(err, storage.ErrUserNotFound) {
			return nil, fmt.Errorf("%s: %w", op, services.ErrUserNotFound)
		}

		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return usr, nil
}

func (a *Auth) Refresh(ctx context.Context, refresh string) (accessToken, refreshToken string, err error) {
	const op = "auth.Refresh"
	log := a.log.With("op", op)

	accessToken, err = a.authGRPC.Refresh(ctx, refresh)
	if err != nil {
		if errors.Is(err, authgrpc.ErrBadRequest) {
			log.Warn("refresh token not found", sl.Err(err))
			return "", "", fmt.Errorf("%s: %w", op, services.ErrBadRequest)
		}

		log.Warn("grpc refresh req error", sl.Err(err))
		return "", "", fmt.Errorf("%s: %w", op, err)
	}

	refreshToken, err = a.authGRPC.UpdateRefreshToken(ctx, refresh)
	if err != nil {
		if errors.Is(err, authgrpc.ErrBadRequest) {
			log.Warn("refresh token not found", sl.Err(err))
			return "", "", fmt.Errorf("%s: %w", op, services.ErrBadRequest)
		}

		log.Warn("grpc update refresh token req error", sl.Err(err))
		return "", "", fmt.Errorf("%s: %w", op, err)
	}

	return accessToken, refreshToken, err
}

func (a *Auth) UpdateProfile(ctx context.Context, req models.UpdateProfileRequest, ssoUserID int64) error {
	const op = "auth.UpdateProfile"
	log := a.log.With("op", op)
	log.Info("trying to update profile")

	if err := a.storage.UpdateProfile(ctx, req, ssoUserID); err != nil {
		log.Warn("postgres update profile error", sl.Err(err))
		if errors.Is(err, storage.ErrUserNotFound) {
			return fmt.Errorf("%s: %w", op, services.ErrUserNotFound)
		}

		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
