package models

import "time"

// ПЛАН
type WorkoutTemplate struct {
	ID        int64              `json:"id"`
	UserID    int64              `json:"-"`
	Title     string             `json:"title"`
	CreatedAt time.Time          `json:"created_at"`
	Exercises []TemplateExercise `json:"exercises"`
}

type TemplateExercise struct {
	ID         int64         `json:"id"`
	ExerciseID int64         `json:"exercise_id"`
	Name       string        `json:"name"`
	Order      int           `json:"order"` // For correct sql saving
	Sets       []TemplateSet `json:"sets"`
}

type TemplateSet struct {
	ID     int64   `json:"id"`
	Reps   int     `json:"reps"`
	Weight float64 `json:"weight"`
	Order  int     `json:"order"`
}

type Workout struct {
	ID         int64             `json:"id"`
	UserID     int64             `json:"-"`
	TemplateID *int64            `json:"template_id,omitempty"` // pointer — может быть nil
	Title      string            `json:"title"`
	StartedAt  *time.Time        `json:"started_at,omitempty"`
	FinishedAt *time.Time        `json:"finished_at,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
	Exercises  []WorkoutExercise `json:"exercises"`
}

type WorkoutExercise struct {
	ID         int64        `json:"id"`
	ExerciseID int64        `json:"exercise_id"`
	Name       string       `json:"name"`
	Order      int          `json:"order"`
	Sets       []WorkoutSet `json:"sets"`
}

type WorkoutSet struct {
	ID          int64   `json:"id"`
	Reps        int     `json:"reps"`
	Weight      float64 `json:"weight"`
	Order       int     `json:"order"`
	IsCompleted bool    `json:"is_completed"`
}

type CreateTemplateReq struct {
	Title     string                     `json:"title"`
	Exercises []CreateTemplateExerciseReq `json:"exercises"`
}

type CreateTemplateExerciseReq struct {
	ExerciseID int64                  `json:"exercise_id"`
	Order      int                    `json:"order"`
	Sets       []CreateTemplateSetReq `json:"sets"`
}

type CreateTemplateSetReq struct {
	Reps   int     `json:"reps"`
	Weight float64 `json:"weight"`
	Order  int     `json:"order"`
}

type UpdateTemplateReq struct {
	Title *string `json:"title,omitempty"`
}

type CreateWorkoutReq struct {
	Title string `json:"title"`
}

type AddExerciseReq struct {
	ExerciseID int64 `json:"exercise_id"`
	Order      int   `json:"order"`
}

type AddSetReq struct {
	Reps   int     `json:"reps"`
	Weight float64 `json:"weight"`
	Order  int     `json:"order"`
}

type UpdateSetReq struct {
	Reps        *int     `json:"reps,omitempty"`
	Weight      *float64 `json:"weight,omitempty"`
	IsCompleted *bool    `json:"is_completed,omitempty"`
}