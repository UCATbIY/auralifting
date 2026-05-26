package app

import (
	httpapp "AuraLift/internal/app/http"
	authgrpc "AuraLift/internal/grpc/auth"
	"AuraLift/internal/services/auth"
	"AuraLift/internal/services/exercises"
	"AuraLift/internal/services/nutrition"
	"AuraLift/internal/services/workouts"
	"AuraLift/storage/postgres"
	"log/slog"
)

type App struct {
	HTTPServer *httpapp.App
	AuthGRPC   *authgrpc.Auth
}

func New(log *slog.Logger, grpcAddr, dsn string, appID int64) (*App, error) {
	storage, err := postgres.New(dsn, log)
	if err != nil {
		return nil, err
	}

	authGRPC, err := authgrpc.New(log, grpcAddr, appID)
	if err != nil {
		return nil, err
	}

	authService := auth.New(log, storage, authGRPC)
	exercisesService := exercises.New(log, storage)
	workoutService := workouts.New(log, storage)
	nutritionService := nutrition.New(log, storage)

	httpApp, err := httpapp.New(log, authService, exercisesService, workoutService, nutritionService)
	if err != nil {
		return nil, err
	}

	return &App{
		HTTPServer: httpApp,
		AuthGRPC:   authGRPC,
	}, nil
}
