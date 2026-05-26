package httpapp

import (
	"AuraLift/internal/handlers"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
	slogchi "github.com/samber/slog-chi"
)

type App struct {
	router           chi.Router
	bindAddr         string
	srv              *http.Server
	log              *slog.Logger
	authSevice       handlers.AuthService
	exercisesService handlers.ExercisesService
	workoutService   handlers.WorkoutService
}

func New(log *slog.Logger, authService handlers.AuthService, excercisesService handlers.ExercisesService, workoutService handlers.WorkoutService, nutritionService handlers.NutritionService) (*App, error) {
	bindAddr := os.Getenv("HTTP_BIND_ADDR")

	r := chi.NewRouter()
	app := &App{
		router:           r,
		bindAddr:         bindAddr,
		log:              log,
		srv:              &http.Server{Addr: bindAddr, Handler: r},
		authSevice:       authService,
		exercisesService: excercisesService,
		workoutService:   workoutService,
	}

	auth := handlers.NewAuthHandler(app.authSevice)
	excercises := handlers.NewExercisesHandler(excercisesService)
	workout := handlers.NewWorkoutHandler(app.workoutService)
	nutrition := handlers.NewNutritionHandler(nutritionService)

	app.configureRouter(auth, excercises, workout, nutrition)

	return app, nil
}

func (a *App) configureRouter(authHandler *handlers.AuthHandler, exercisesHandler *handlers.ExercisesHandler, workoutHandler *handlers.WorkoutHandler, nutritionHandler *handlers.NutritionHandler) {
	a.router.Use(middleware.RequestID)
	a.router.Use(middleware.RealIP)
	a.router.Use(slogchi.New(a.log))
	a.router.Use(middleware.Recoverer)

	a.router.Use(httprate.LimitByIP(100, time.Minute))

	a.router.Mount("/api/v1", a.routerApiV1(authHandler, exercisesHandler, workoutHandler, nutritionHandler))
}

func (a *App) routerApiV1(authHandler *handlers.AuthHandler, exercisesHandler *handlers.ExercisesHandler, workoutHandler *handlers.WorkoutHandler, nutritionHandler *handlers.NutritionHandler) http.Handler {
	r := chi.NewRouter()

	r.Post("/auth/register", authHandler.Register())
	r.Post("/auth/login", authHandler.Login())

	r.Group(func(r chi.Router) {
		r.Use(handlers.AuthMiddleware())

		r.Post("/auth/logout", authHandler.Logout())
		r.Delete("/auth/user/delete", authHandler.DeleteUser())
		r.Post("/auth/user/refresh", authHandler.Refresh())
		r.Get("/profile/me", authHandler.ProfileWhoAmI())
		r.Patch("/profile/me", authHandler.UpdateProfile())

		r.Get("/exercises", exercisesHandler.GetAll())
		r.Get("/exercise/{id}", exercisesHandler.GetByID())
		r.Get("/exercises/muscle", exercisesHandler.GetByMuscle())
		r.Get("/exercises/group", exercisesHandler.GetByMuscleGroup())

		r.Post("/templates", workoutHandler.CreateTemplate())
		r.Get("/templates", workoutHandler.GetTemplates())
		r.Get("/templates/{template_id}", workoutHandler.GetTemplate())
		r.Delete("/templates/{template_id}", workoutHandler.DeleteTemplate())
		r.Post("/templates/{template_id}/exercises", workoutHandler.AddTemplateExercise())
		r.Post("/templates/exercises/{exercise_id}/sets", workoutHandler.AddTemplateSet())

		r.Post("/workouts", workoutHandler.CreateWorkout())
		r.Get("/workouts", workoutHandler.GetWorkouts())
		r.Get("/workouts/{workout_id}", workoutHandler.GetWorkout())
		r.Delete("/workouts/{workout_id}", workoutHandler.DeleteWorkout())
		r.Post("/workouts/{workout_id}/finish", workoutHandler.FinishWorkout())
		r.Post("/workouts/{workout_id}/exercises", workoutHandler.AddWorkoutExercise())
		r.Post("/workouts/exercises/{exercise_id}/sets", workoutHandler.AddWorkoutSet())
		r.Patch("/workouts/sets/{set_id}", workoutHandler.UpdateSet())
		r.Delete("/workouts/sets/{set_id}", workoutHandler.DeleteSet())

		r.Get("/nutrition/logs", nutritionHandler.NutritionHistory())
		r.Post("/nutrition/save", nutritionHandler.SetNutritionInfo())
		r.Post("/nutrition/change", nutritionHandler.ChangeNutritionInfo())
	})

	return r
}

func (a *App) Run() error {
	const op = "httpapp.Run"
	log := a.log.With(slog.String("op", op), slog.String("port", a.bindAddr))
	log.Info("Starting HTTP server", slog.String("port", a.bindAddr))
	return a.srv.ListenAndServe()
}

func (a *App) MustRun() {
	if err := a.Run(); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return
		}
		panic(err)
	}
}

func (a *App) Stop() error {
	const op = "httpapp.Stop"
	log := a.log.With(slog.String("op", op))
	log.Info("Stopping HTTP server", slog.String("port", a.bindAddr))

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	err := a.srv.Shutdown(ctx)
	if err != nil {
		return err
	}

	log.Info("HTTP server succesfully stopped!")
	return nil
}
