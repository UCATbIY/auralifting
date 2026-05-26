package postgres

import (
	"AuraLift/internal/lib/logger/sl"
	"AuraLift/internal/models"
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
)

func (s *Storage) GetNutritionInfoBeforeAfter(ctx context.Context, before, after time.Time, ssoUserID int64) ([]models.NutritionInfo, error) {
	const op = "postgres.nutrition.GetNutritionInfo (Before/After)"
	log := s.log.With("op", op)

	var history []models.NutritionInfo
	err := s.db.SelectContext(ctx, &history, "SELECT kcal, protein, fats, carbs, date FROM nutrition WHERE user_id = $1 AND date BETWEEN $2 AND $3 ORDER BY date DESC", ssoUserID, before, after)
	if err != nil {
		log.Warn("history load error", sl.Err(err))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return history, err
}

func (s *Storage) ChangeNutritionInfo(ctx context.Context, date time.Time, ssoUserID int64, req *models.ChangeNutritionInfoRequest) error {
	const op = "postgres.nutrition.ChangeNutritionInfo"
	log := s.log.With("op", op)
	
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	updateBuilder := psql.Update("nutrition").Where(squirrel.Eq{"user_id": ssoUserID})

	if req.Calories != nil {
		updateBuilder = updateBuilder.Set("kcal", *req.Calories)
	}
	if req.Protein != nil {
		updateBuilder = updateBuilder.Set("protein", *req.Protein)
	}
	if req.Fats != nil {
		updateBuilder = updateBuilder.Set("fats", *req.Fats)
	}
	if req.Carbs != nil {
		updateBuilder = updateBuilder.Set("carbs", *req.Carbs)
	}

	query, args, err := updateBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	result, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		log.Warn("patch nutrition error", sl.Err(err))
		return fmt.Errorf("%s: failed to execute query: %w", op, err)
	}

	if n, _ := result.RowsAffected(); n == 0 {
		return fmt.Errorf("%s: %w", op, sql.ErrNoRows)
	}

	return nil
}

func (s *Storage) GetNutritionInfoBefore(ctx context.Context, before time.Time, ssoUserID int64) ([]models.NutritionInfo, error) {
	const op = "postgres.nutrition.GetNutritionInfo (Before)"
	log := s.log.With("op", op)

	var history []models.NutritionInfo
	err := s.db.SelectContext(ctx, &history, "SELECT kcal, proteins, fats, carbs, date FROM nutrition WHERE user_id = $1 AND date < $2 ORDER BY date DESC", ssoUserID, before)
	if err != nil {
		log.Warn("history load error", sl.Err(err))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return history, err
}

func (s *Storage) GetNutritionInfoAfter(ctx context.Context, before time.Time, ssoUserID int64) ([]models.NutritionInfo, error) {
	const op = "postgres.nutrition.GetNutritionInfo (After)"
	log := s.log.With("op", op)

	var history []models.NutritionInfo
	err := s.db.SelectContext(ctx, &history, "SELECT kcal, protein, fats, carbs, date FROM nutrition WHERE user_id = $1 AND date > $2 ORDER BY date DESC", ssoUserID, before)
	if err != nil {
		log.Warn("history load error", sl.Err(err))
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return history, err
}

func (s *Storage) SetNutritionInfo(ctx context.Context, req models.SaveNutritionInfoRequest, ssoUserID int64) (int64, error) {
	const op = "postgres.nutrition.SetNutritionInfo"
	log := s.log.With("op", op)

	var id int64
	err := s.db.QueryRowContext(ctx, "INSERT INTO nutrition(user_id, kcal, protein, fats, carbs) VALUES ($1, $2, $3, $4, $5) RETURNING id", ssoUserID, req.Calories, req.Protein, req.Fats, req.Carbs).Scan(&id)
	if err != nil {
		log.Warn("nutrition save error", sl.Err(err))
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}
