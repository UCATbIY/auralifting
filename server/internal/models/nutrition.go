package models

import "time"

type NutritionInfo struct {
	Calories int64     `json:"calories" db:"kcal" validate:"required"`
	Protein  int64     `json:"protein" db:"protein" validate:"required"`
	Fats     int64     `json:"fats" db:"fats" validate:"required"`
	Carbs    int64     `json:"carbs" db:"carbs" validate:"required"`
	Date     time.Time `json:"date" db:"date"`
}

type SaveNutritionInfoRequest struct {
	Calories int64     `json:"calories" db:"kcal" validate:"required"`
	Protein  int64     `json:"protein" db:"protein" validate:"required"`
	Fats     int64     `json:"fats" db:"fats" validate:"required"`
	Carbs    int64     `json:"carbs" db:"carbs" validate:"required"`
}

type ChangeNutritionInfoRequest struct {
	Calories *int64 `json:"calories" db:"kcal" validate:"required"`
	Protein  *int64 `json:"protein" db:"protein" validate:"required"`
	Fats     *int64 `json:"fats" db:"fats" validate:"required"`
	Carbs    *int64 `json:"carbs" db:"carbs" validate:"required"`
}

type NutritionRequestInfoDateIdentifier struct {
	Before *time.Time `json:"before"`
	After  *time.Time `json:"after"`
}
