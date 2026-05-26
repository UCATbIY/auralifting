package nutrition

import (
	"AuraLift/internal/lib/logger/sl"
	"AuraLift/internal/models"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"
)

type Storage interface {
	GetNutritionInfoBeforeAfter(ctx context.Context, before, after time.Time, ssoUserID int64) ([]models.NutritionInfo, error)
	ChangeNutritionInfo(ctx context.Context, date time.Time, ssoUserID int64, req *models.ChangeNutritionInfoRequest) error
	GetNutritionInfoBefore(ctx context.Context, before time.Time, ssoUserID int64) ([]models.NutritionInfo, error)
	GetNutritionInfoAfter(ctx context.Context, before time.Time, ssoUserID int64) ([]models.NutritionInfo, error)
	SetNutritionInfo(ctx context.Context, req models.SaveNutritionInfoRequest, ssoUserID int64) (int64, error)
}

type NutritionService struct {
	log     *slog.Logger
	storage Storage
}

func New(log *slog.Logger, storage Storage) *NutritionService {
	return &NutritionService{
		log:     log,
		storage: storage,
	}
}

func (n *NutritionService) CalculateNutrition(ctx context.Context, user *models.User) models.NutritionInfo {
	bmr := 10*float64(user.Weight) + 6.25*float64(user.Height) - 5*float64(user.Age)

	if user.Sex == "male" {
		bmr += 5
	} else {
		bmr -= 161
	}

	activityMultiplier := mapActivityLevel(user.ActivityLevel)
	tdee := bmr * activityMultiplier

	var targetKcal float64
	switch user.Goal {
	case "mass":
		targetKcal = tdee + 400
	case "cut":
		targetKcal = tdee - 400
	default:
		targetKcal = tdee
	}

	var pRatio, fRatio float64
	if user.Sex == "male" {
		pRatio = 2.0
		fRatio = 0.9
	} else {
		pRatio = 1.7
		fRatio = 1.1
	}

	proteinGrams := float64(user.Weight) * pRatio
	fatsGrams := float64(user.Weight) * fRatio

	proteinKcal := proteinGrams * 4
	fatsKcal := fatsGrams * 9
	carbsGrams := (targetKcal - proteinKcal - fatsKcal) / 4

	if carbsGrams < float64(user.Weight) {
		carbsGrams = float64(user.Weight)
	}

	res := models.NutritionInfo{
		Calories: int64(math.Ceil(targetKcal)),
		Protein:  int64(math.Ceil(proteinGrams)),
		Fats:     int64(math.Ceil(fatsGrams)),
		Carbs:    int64(math.Ceil(carbsGrams)),
	}

	n.ApplyHardCaps(&res, user.Weight)
	return res
}

func (n *NutritionService) ApplyHardCaps(res *models.NutritionInfo, weight int64) {
	if res.Protein > 250 {
		res.Protein = 240
	}

	maxFats := 1.5 * float64(weight)
	if res.Fats > int64(maxFats) {
		res.Fats = int64(maxFats)
	}
	if res.Fats > 150 {
		res.Fats = 150
	}
}

func (n *NutritionService) GetNutritionInfo(ctx context.Context, dates models.NutritionRequestInfoDateIdentifier, ssoUserID int64) ([]models.NutritionInfo, error) {
	const op = "nutrition.GetNutritionInfo"
	log := n.log.With("op", op)

	switch {
	case dates.After != nil && dates.Before != nil:
		history, err := n.storage.GetNutritionInfoBeforeAfter(ctx, *dates.Before, *dates.After, ssoUserID)
		if err != nil {
			log.Warn("get history (before/after) error", sl.Err(err))
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return history, err
	case dates.After != nil && dates.Before == nil:
		history, err := n.storage.GetNutritionInfoAfter(ctx, *dates.After, ssoUserID)
		if err != nil {
			log.Warn("get history (after) error", sl.Err(err))
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return history, err
	case dates.Before != nil && dates.After == nil:
		history, err := n.storage.GetNutritionInfoBefore(ctx, *dates.Before, ssoUserID)
		if err != nil {
			log.Warn("get history (before) error", sl.Err(err))
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return history, err
	default:
		log.Warn("get nutririon invalid date")
		return nil, fmt.Errorf("%s: %w", op, errors.New("invalid dates")) // tODO: const
	}
}

func (n *NutritionService) SetNutritionInfo(ctx context.Context, req models.SaveNutritionInfoRequest, ssoUserID int64) (int64, error) {
	const op = "nutrition.SetNutritionInfo"
	log := n.log.With("op", op)
	
	id, err := n.storage.SetNutritionInfo(ctx, req, ssoUserID)
	if err != nil {
		log.Warn("save nutrition log error", sl.Err(err))
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, err
}

func (n *NutritionService) PatchNutritionInfo(ctx context.Context, req *models.ChangeNutritionInfoRequest, ssoUserID int64) error {
	const op = "nutrition.SetNutritionInfo"
	log := n.log.With("op", op)
	
	err := n.storage.ChangeNutritionInfo(ctx, time.Now(), ssoUserID, req)
	if err != nil {
		log.Warn("change nutrition log error", sl.Err(err))
		return fmt.Errorf("%s: %w", op, err)
	}

	return err
}

func mapActivityLevel(level int64) float64 {
	switch {
	case level <= 2:
		return 1.2
	case level <= 4:
		return 1.375
	case level <= 6:
		return 1.55
	case level <= 8:
		return 1.725
	default:
		return 1.9
	}
}
