package postgres

import (
	"AuraLift/internal/lib/logger/sl"
	"AuraLift/internal/models"
	"AuraLift/storage"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jmoiron/sqlx"

	"github.com/Masterminds/squirrel"
	"github.com/lib/pq"
	_ "github.com/lib/pq"
)

const (
	errUniqueViolation     = "23505"
	errForeignKeyViolation = "23503"
	errCheckViolation      = "23514"
)

var muscleGroups = map[string][]string{
	"chest": {
		"pectorals",
	},
	"shoulders": {
		"front_delts",
		"side_delts",
		"rear_delts",
	},
	"arms": {
		"triceps",
		"biceps",
		"forearms",
	},
	"back": {
		"lats",
		"rhomboids",
		"traps",
		"spinal_erectors",
		"lower_back",
	},
	"legs": {
		"quads",
		"tibialis_anterior",
		"hamstrings",
		"glutes",
		"calves",
		"adductors",
		"abductors",
	},
	"core": {
		"abs",
		"obliques",
		"transverse_abdominis",
	},
}

//TODO: migrate to sqlx

type Storage struct {
	db  *sqlx.DB
	log *slog.Logger
}

func New(url string, log *slog.Logger) (*Storage, error) {
	const op = "postgres.New"

	db, err := sqlx.Connect("postgres", url)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	strg := &Storage{
		db:  db,
		log: log,
	}

	return strg, nil
}

func (s *Storage) SaveUser(ctx context.Context, ssoUserID int64, username, city, gym, goal, sex, contact, avatarURL string, constraints []string, weight, height, daysAWeek, experience, activityLevel, age int64) (int64, error) {
	const op = "postgres.SaveUser"

	var id int64
	err := s.db.QueryRowContext(ctx,
		"INSERT INTO users(sso_user_id, username, city, gym, days_a_week, experience, weight, height, goal, sex, age, activity_level, constraints, contact, avatar_url) VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15) RETURNING id",
		ssoUserID, username, city, gym, daysAWeek, experience, weight, height, goal, sex, age, activityLevel, constraints, contact, avatarURL,
	).Scan(&id)

	if err != nil {
		s.log.Warn("save user error", sl.Err(err))
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			switch pqErr.Code {
			case errUniqueViolation:
				return 0, fmt.Errorf("%s: %w", op, storage.ErrUserExists)
			case errCheckViolation:
				return 0, fmt.Errorf("%s: invalid field: %w", op, err)
			}
		}

		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Storage) DeleteUser(ctx context.Context, ssoUserID int64) error {
	const op = "postgres.DeleteUser"

	res, err := s.db.ExecContext(ctx, "DELETE FROM users WHERE sso_user_id = $1", ssoUserID)
	if err != nil {
		s.log.Warn("delete user error", sl.Err(err))
		return fmt.Errorf("%s: %w", op, err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if count <= 0 {
		return fmt.Errorf("%s: %w", op, storage.ErrUserNotFound)
	}

	return nil
}

func (s *Storage) GetUserBySSOID(ctx context.Context, ssoUserID int64) (*models.User, error) {
	const op = "postgres.GetUserFromSSOID"

	usr := &models.User{}
	query := `
        SELECT id, sso_user_id, username, city, gym, days_a_week, experience, weight, height, goal, constraints, contact, avatar_url, created_at, updated_at, sex, age, activity_level
        FROM users WHERE sso_user_id = $1`

	err := s.db.QueryRowContext(ctx, query, ssoUserID).Scan(
		&usr.ID,
		&usr.SSOUserID,
		&usr.Username,
		&usr.City,
		&usr.Gym,
		&usr.DaysAWeek,
		&usr.Experience,
		&usr.Weight,
		&usr.Height,
		&usr.Goal,
		pq.Array(&usr.Constraints),
		&usr.Contact,
		&usr.AvatarURL,
		&usr.CreatedAt,
		&usr.UpdatedAt,
		&usr.Sex,
		&usr.Age,
		&usr.ActivityLevel,
	)

	if err != nil {
		s.log.Warn("get user error", sl.Err(err))
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, storage.ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return usr, nil
}

func (s *Storage) UpdateProfile(ctx context.Context, req models.UpdateProfileRequest, ssoUserID int64) error {
	const op = "postgres.UpdateProfile"

	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	updateBuilder := psql.Update("users").Where(squirrel.Eq{"sso_user_id": ssoUserID}).Set("updated_at", squirrel.Expr("NOW()"))

	if req.Username != nil {
		updateBuilder = updateBuilder.Set("username", *req.Username)
	}
	if req.City != nil {
		updateBuilder = updateBuilder.Set("city", *req.City)
	}
	if req.Gym != nil {
		updateBuilder = updateBuilder.Set("gym", *req.Gym)
	}
	if req.DaysAWeek != nil {
		updateBuilder = updateBuilder.Set("days_a_week", *req.DaysAWeek)
	}
	if req.Experience != nil {
		updateBuilder = updateBuilder.Set("experience", *req.Experience)
	}
	if req.Weight != nil {
		updateBuilder = updateBuilder.Set("weight", *req.Weight)
	}
	if req.Height != nil {
		updateBuilder = updateBuilder.Set("height", *req.Height)
	}
	if req.Goal != nil {
		updateBuilder = updateBuilder.Set("goal", *req.Goal)
	}
	if req.Constraints != nil {
		updateBuilder = updateBuilder.Set("constraints", pq.Array(req.Constraints))
	}
	if req.Contact != nil {
		updateBuilder = updateBuilder.Set("contact", *req.Contact)
	}
	if req.AvatarURL != nil {
		updateBuilder = updateBuilder.Set("avatar_url", *req.AvatarURL)
	}
	if req.ActivityLevel != nil {
		updateBuilder = updateBuilder.Set("activity_level", *req.ActivityLevel)
	}
	if req.Age != nil {
		updateBuilder = updateBuilder.Set("age", *req.Age) // TODO: add date of birth
	}

	query, args, err := updateBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("%s: failed to build query: %w", op, err)
	}

	s.log.Debug("DEBUG UPDATE QUERY",
		slog.String("query", query),
		slog.Any("args", args),
		slog.Int64("sso_user_id", ssoUserID),
	)

	result, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		s.log.Warn("patch profile error", sl.Err(err))
		return fmt.Errorf("%s: failed to execute query: %w", op, err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("%s: %w", op, storage.ErrUserNotFound)
	}

	return nil
}

func (s *Storage) GetExercises(ctx context.Context) ([]models.Exercise, error) {
	const op = "storage.GetExercises"
	var result = make([]models.Exercise, 0)

	rows, err := s.db.QueryContext(ctx, "SELECT id, name, muscles, gif_url FROM exercises")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	for rows.Next() {
		var exc models.Exercise
		if err := rows.Scan(&exc.ID, &exc.Name, pq.Array(&exc.Muscles), &exc.GifURL); err != nil {
			s.log.Warn("error while scanning exercise", sl.Err(err))
			continue
		}
		result = append(result, exc)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return result, nil
}

func (s *Storage) GetExerciseByID(ctx context.Context, eid int64) (*models.Exercise, error) {
	const op = "storage.GetExerciseByID"

	var exc models.Exercise
	err := s.db.QueryRowContext(ctx, "SELECT id, name, muscles, gif_url FROM exercises WHERE id = $1", eid).Scan(&exc.ID, &exc.Name, pq.Array(&exc.Muscles), &exc.GifURL)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, storage.ErrExercisesNotFound)
		}

		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &exc, nil
}

func (s *Storage) GetExercisesByMuscle(ctx context.Context, muscle string) ([]models.Exercise, error) {
	const op = "storage.GetExercisesByMuscle"
	muscle = strings.ToLower(muscle)
	var result = make([]models.Exercise, 0)

	rows, err := s.db.QueryContext(ctx, "SELECT id, name, muscles, gif_url FROM exercises WHERE $1 = ANY(muscles)", muscle)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	for rows.Next() {
		var exc models.Exercise
		if err := rows.Scan(&exc.ID, &exc.Name, pq.Array(&exc.Muscles), &exc.GifURL); err != nil {
			s.log.Warn("error while scanning exercise", sl.Err(err))
			continue
		}
		result = append(result, exc)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return result, nil
}

func (s *Storage) GetExercisesByMuscleGroup(ctx context.Context, muscleGroup string) ([]models.Exercise, error) {
	const op = "storage.GetExercisesByMuscle"
	var result = make([]models.Exercise, 0)

	muscleGroupArray, ok := muscleGroups[strings.ToLower(muscleGroup)]
	if !ok {
		return []models.Exercise{}, nil
	}

	rows, err := s.db.QueryContext(ctx, "SELECT id, name, muscles, gif_url FROM exercises WHERE muscles && $1", pq.Array(muscleGroupArray))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, storage.ErrExercisesNotFound)
		}

		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	for rows.Next() {
		var exc models.Exercise
		if err := rows.Scan(&exc.ID, &exc.Name, pq.Array(&exc.Muscles), &exc.GifURL); err != nil {
			s.log.Warn("error while scanning exercise", sl.Err(err))
			continue
		}
		result = append(result, exc)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return result, nil
}
