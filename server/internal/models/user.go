package models

import "time"

type User struct {
	ID            int64     `db:"id" json:"id"`
	SSOUserID     int64     `db:"sso_user_id" json:"sso_user_id"`
	Username      string    `db:"username" json:"username"` // Используем указатель для nullable полей
	City          string    `db:"city" json:"city"`
	Gym           string    `db:"gym" json:"gym"`
	DaysAWeek     int64     `db:"days_a_week" json:"days_a_week"`
	Experience    int64     `db:"experience" json:"experience"`
	Weight        int64     `db:"weight" json:"weight"`
	Height        int64     `db:"height" json:"height"`
	Goal          string    `db:"goal" json:"goal"` // 'mass', 'cut', 'maintain'
	Constraints   []string  `db:"constraints" json:"constraints"`
	Sex           string    `db:"sex" json:"sex"`
	Age           int64     `db:"age" json:"age"`
	ActivityLevel int64     `db:"activity_level" json:"activity_level"`
	Contact       string    `db:"contact" json:"contact"`
	AvatarURL     string    `db:"avatar_url" json:"avatar_url"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
}

type UpdateProfileRequest struct {
	Username      *string  `json:"username"`
	City          *string  `json:"city"`
	Gym           *string  `json:"gym"`
	DaysAWeek     *int64   `json:"days_a_week"`
	Experience    *int64   `json:"experience"`
	Weight        *int64   `json:"weight"`
	Height        *int64   `json:"height"`
	Goal          *string  `json:"goal"`
	Constraints   []string `json:"constraints"`
	Sex           *string  `json:"sex"`
	Age           *int64   `json:"age"`
	ActivityLevel *int64   `json:"activity_level"`
	Contact       *string  `json:"contact"`
	AvatarURL     *string  `json:"avatar_url"`
}

type UserIdentifier interface {
	isUserIdentifier()
}

type EmailIdentifier string

func (EmailIdentifier) isUserIdentifier() {}

type UsernameIdentifier string

func (UsernameIdentifier) isUserIdentifier() {}

type IDIdentifier int64

func (IDIdentifier) isUserIdentifier() {}
