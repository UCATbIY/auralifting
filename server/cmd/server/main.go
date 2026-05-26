package main

import (
	"AuraLift/internal/app"
	"AuraLift/internal/config"
	"AuraLift/internal/lib/logger/sl"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/dusted-go/logging/prettylog"
	"github.com/joho/godotenv"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Info("No .env file found, relying on system environment variables")
	}

	cfg := config.MustLoad()
	log := setupLogger(cfg.Env)
	log.Info("config parsed succeccfully")

	if os.Getenv("GRPC_ADDR") == "" {
		panic("env variable GRPC_ADDR is empty")
	}

	apps, err := app.New(log, os.Getenv("GRPC_ADDR"), cfg.DB.ConnectionString, cfg.AppID)
	if err != nil {
		panic(err)
	}

	go apps.HTTPServer.MustRun()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	sig := <-stop
	log.Info("stopping application", slog.String("signal", sig.String()))

	err = apps.AuthGRPC.Close()
	if err != nil {
		log.Warn("error while trying to close http server", sl.Err(err))
	}

	err = apps.HTTPServer.Stop()
	if err != nil {
		log.Warn("error while trying to close http server", sl.Err(err))
	}

	log.Info("application stop")
}

func setupLogger(env string) *slog.Logger {
	var handler slog.Handler
	switch env {
	case envLocal:
		handler = prettylog.NewHandler(&slog.HandlerOptions{Level: slog.LevelDebug})
	case envDev:
		handler = prettylog.NewHandler(&slog.HandlerOptions{Level: slog.LevelDebug})
	case envProd:
		handler = prettylog.NewHandler(&slog.HandlerOptions{Level: slog.LevelWarn})
	}

	return slog.New(handler)
}
