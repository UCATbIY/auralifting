package postgres

import (
	"AuraLift/internal/models"
	"context"
	"database/sql"
	"fmt"
	"time"
)

type flatTemplateRow struct {
	// Template
	TID        int64     `db:"t_id"`
	TUserID    int64     `db:"t_user_id"`
	TTitle     string    `db:"t_title"`
	TCreatedAt time.Time `db:"t_created_at"`

	// TemplateExercise
	TEID         *int64  `db:"te_id"`
	TEExerciseID *int64  `db:"te_exercise_id"`
	TEName       *string `db:"te_name"`
	TEOrder      *int    `db:"te_order"`

	// TemplateSet
	TSID     *int64   `db:"ts_id"`
	TSReps   *int     `db:"ts_reps"`
	TSWeight *float64 `db:"ts_weight"`
	TSOrder  *int     `db:"ts_order"`
}

type flatWorkoutRow struct {
	// Workout
	WID         int64      `db:"w_id"`
	WUserID     int64      `db:"w_user_id"`
	WTemplateID *int64     `db:"w_template_id"`
	WTitle      string     `db:"w_title"`
	WStartedAt  *time.Time `db:"w_started_at"`
	WFinishedAt *time.Time `db:"w_finished_at"`
	WCreatedAt  time.Time  `db:"w_created_at"`

	// WorkoutExercise
	WEID         *int64  `db:"we_id"`
	WEExerciseID *int64  `db:"we_exercise_id"`
	WEName       *string `db:"we_name"`
	WEOrder      *int    `db:"we_order"`

	// WorkoutSet
	WSID          *int64   `db:"ws_id"`
	WSReps        *int     `db:"ws_reps"`
	WSWeight      *float64 `db:"ws_weight"`
	WSOrder       *int     `db:"ws_order"`
	WSIsCompleted *bool    `db:"ws_is_completed"`
}

func assembleTemplate(rows []flatTemplateRow) (*models.WorkoutTemplate, error) {
	if len(rows) == 0 {
		return nil, nil
	}

	tpl := &models.WorkoutTemplate{
		ID:        rows[0].TID,
		UserID:    rows[0].TUserID,
		Title:     rows[0].TTitle,
		CreatedAt: rows[0].TCreatedAt,
		Exercises: []models.TemplateExercise{},
	}

	exMap := make(map[int64]int) // te_id → index

	for _, r := range rows {
		if r.TEID == nil {
			continue
		}

		exIdx, exists := exMap[*r.TEID]
		if !exists {
			ex := models.TemplateExercise{
				ID:         *r.TEID,
				ExerciseID: *r.TEExerciseID,
				Name:       derefString(r.TEName),
				Order:      derefInt(r.TEOrder),
				Sets:       []models.TemplateSet{},
			}
			tpl.Exercises = append(tpl.Exercises, ex)
			exMap[*r.TEID] = len(tpl.Exercises) - 1
			exIdx = exMap[*r.TEID]
		}

		if r.TSID != nil {
			tpl.Exercises[exIdx].Sets = append(tpl.Exercises[exIdx].Sets, models.TemplateSet{
				ID:     *r.TSID,
				Reps:   *r.TSReps,
				Weight: *r.TSWeight,
				Order:  *r.TSOrder,
			})
		}
	}
	return tpl, nil
}

func assembleWorkout(rows []flatWorkoutRow) (*models.Workout, error) {
	if len(rows) == 0 {
		return nil, nil
	}

	w := &models.Workout{
		ID:         rows[0].WID,
		UserID:     rows[0].WUserID,
		TemplateID: rows[0].WTemplateID,
		Title:      rows[0].WTitle,
		StartedAt:  rows[0].WStartedAt,
		FinishedAt: rows[0].WFinishedAt,
		CreatedAt:  rows[0].WCreatedAt,
		Exercises:  []models.WorkoutExercise{},
	}

	exMap := make(map[int64]int)

	for _, r := range rows {
		if r.WEID == nil {
			continue
		}

		exIdx, exists := exMap[*r.WEID]
		if !exists {
			ex := models.WorkoutExercise{
				ID:         *r.WEID,
				ExerciseID: *r.WEExerciseID,
				Name:       derefString(r.WEName),
				Order:      derefInt(r.WEOrder),
				Sets:       []models.WorkoutSet{},
			}
			w.Exercises = append(w.Exercises, ex)
			exMap[*r.WEID] = len(w.Exercises) - 1
			exIdx = exMap[*r.WEID]
		}

		if r.WSID != nil {
			w.Exercises[exIdx].Sets = append(w.Exercises[exIdx].Sets, models.WorkoutSet{
				ID:          *r.WSID,
				Reps:        *r.WSReps,
				Weight:      *r.WSWeight,
				Order:       *r.WSOrder,
				IsCompleted: *r.WSIsCompleted,
			})
		}
	}
	return w, nil
}

func derefString(s *string) string {
	if s != nil {
		return *s
	}
	return ""
}

func derefInt(i *int) int {
	if i != nil {
		return *i
	}
	return 0
}

func (s *Storage) CreateTemplate(ctx context.Context, userID int64, title string) (int64, error) {
	const op = "postgres.workouts.CreateTemplate"

	var id int64
	if err := s.db.QueryRowContext(ctx, "INSERT into workout_templates (user_id, title, created_at) VALUES ($1, $2, NOW()) RETURNING id", userID, title).Scan(&id); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Storage) AddTemplateExercise(ctx context.Context, templateID, exerciseID int64, order int) (int64, error) {
	const op = "postgres.workouts.AddTemplateExercise"

	var id int64
	if err := s.db.QueryRowContext(ctx, "INSERT into template_exercises (template_id, exercise_id, order_num) VALUES ($1, $2, $3) RETURNING id", templateID, exerciseID, order).Scan(&id); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Storage) AddTemplateSet(ctx context.Context, templateExerciseID int64, reps int, weight float64, order int) (int64, error) {
	const op = "postgres.workouts.AddTemplateSet"
	var id int64

	if err := s.db.QueryRowxContext(ctx, `INSERT INTO template_sets (template_exercise_id, reps, weight, order_num) VALUES ($1, $2, $3, $4) RETURNING id`, templateExerciseID, reps, weight, order).Scan(&id); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Storage) GetTemplate(ctx context.Context, templateID, userID int64) (*models.WorkoutTemplate, error) {
	const op = "postgres.workouts.GetTemplate"

	var rows []flatTemplateRow
	if err := s.db.SelectContext(ctx, &rows, `
		SELECT
			t.id AS t_id, t.user_id AS t_user_id, t.title AS t_title, t.created_at AS t_created_at,
			te.id AS te_id, te.exercise_id AS te_exercise_id, e.name AS te_name, te.order_num AS te_order,
			ts.id AS ts_id, ts.reps AS ts_reps, ts.weight AS ts_weight, ts.order_num AS ts_order
		FROM workout_templates t
		LEFT JOIN template_exercises te ON te.template_id = t.id
		LEFT JOIN exercises e ON e.id = te.exercise_id
		LEFT JOIN template_sets ts ON ts.template_exercise_id = te.id
		WHERE t.id = $1 AND t.user_id = $2
		ORDER BY te.order_num ASC, ts.order_num ASC
		`, templateID, userID); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if len(rows) == 0 || rows[0].TID == 0 {
		return nil, fmt.Errorf("%s: %w", op, sql.ErrNoRows)
	}

	return assembleTemplate(rows)
}

func (s *Storage) GetTemplates(ctx context.Context, userID int64) ([]*models.WorkoutTemplate, error) {
	const op = "postgres.workouts.GetTemplates"

	var templates []*models.WorkoutTemplate
	if err := s.db.SelectContext(ctx, &templates, `
        SELECT id, user_id, title, created_at
        FROM workout_templates
        WHERE user_id = $1
        ORDER BY created_at DESC
    `, userID); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return templates, nil
}

func (s *Storage) DeleteTemplate(ctx context.Context, templateID, userID int64) error {
	const op = "postgres.workouts.DeleteTemplates"

	res, err := s.db.ExecContext(ctx, `
        DELETE FROM workout_templates
        WHERE id = $1 AND user_id = $2
    `, templateID, userID)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("%s: %w", op, sql.ErrNoRows)
	}

	return nil
}

func (s *Storage) CreateWorkout(ctx context.Context, userID int64, templateID *int64, title string) (int64, error) {
	const op = "postgres.workouts.CreateWorkouts"

	var id int64
	if err := s.db.QueryRowxContext(ctx, `
        INSERT INTO workouts (user_id, template_id, title, created_at)
        VALUES ($1, $2, $3, NOW())
        RETURNING id
    `, userID, templateID, title).Scan(&id); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Storage) AddExercise(ctx context.Context, workoutID, exerciseID int64, order int) (int64, error) {
	const op = "postgres.workouts.AddExercise"

	var id int64
	if err := s.db.QueryRowxContext(ctx, `
        INSERT INTO workout_exercises (workout_id, exercise_id, order_num)
        VALUES ($1, $2, $3)
        RETURNING id
    `, workoutID, exerciseID, order).Scan(&id); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Storage) AddSet(ctx context.Context, workoutExerciseID int64, reps int, weight float64, order int) (int64, error) {
	const op = "postgres.workouts.AddSet"

	var id int64
	if err := s.db.QueryRowxContext(ctx, `
        INSERT INTO workout_sets (workout_exercise_id, reps, weight, order_num, is_completed)
        VALUES ($1, $2, $3, $4, FALSE)
        RETURNING id
    `, workoutExerciseID, reps, weight, order).Scan(&id); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

// TODO: maybe how patch profile
func (s *Storage) UpdateSet(ctx context.Context, setID int64, reps int, weight float64, isCompleted bool) error {
	const op = "posgres.workouts.UpdateSet"

	_, err := s.db.ExecContext(ctx, `
        UPDATE workout_sets
        SET reps = $1, weight = $2, is_completed = $3
        WHERE id = $4
    `, reps, weight, isCompleted, setID)

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Storage) DeleteSet(ctx context.Context, setID, userID int64) error {
	const op = "postgres.workouts.DeleteSet"

	res, err := s.db.ExecContext(ctx, `
        DELETE FROM workout_sets ws
        USING workout_exercises we, workouts w
        WHERE ws.workout_exercise_id = we.id
          AND we.workout_id = w.id
          AND ws.id = $1
          AND w.user_id = $2
    `, setID, userID)

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("%s: %w", op, sql.ErrNoRows)
	}

	return nil
}

func (s *Storage) FinishWorkout(ctx context.Context, workoutID, userID int64) error {
	const op = "postgres.workouts.FinishWorkout"

	res, err := s.db.ExecContext(ctx, `
        UPDATE workouts
        SET finished_at = NOW()
        WHERE id = $1 AND user_id = $2
    `, workoutID, userID)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("%s: %w", op, sql.ErrNoRows)
	}

	return nil
}

func (s *Storage) GetWorkout(ctx context.Context, workoutID, userID int64) (*models.Workout, error) {
	const op = "postgres.workouts.GetWorkout"

	var rows []flatWorkoutRow
	err := s.db.SelectContext(ctx, &rows, `
        SELECT
            w.id AS w_id, w.user_id AS w_user_id, w.template_id AS w_template_id,
            w.title AS w_title, w.started_at AS w_started_at,
            w.finished_at AS w_finished_at, w.created_at AS w_created_at,
            we.id AS we_id, we.exercise_id AS we_exercise_id,
            we.order_num AS we_order,
            ws.id AS ws_id, ws.reps AS ws_reps, ws.weight AS ws_weight,
            ws.order_num AS ws_order, ws.is_completed AS ws_is_completed
        FROM workouts w
        LEFT JOIN workout_exercises we ON we.workout_id = w.id
        LEFT JOIN workout_sets ws ON ws.workout_exercise_id = we.id
        WHERE w.id = $1 AND w.user_id = $2
        ORDER BY we.order_num ASC, ws.order_num ASC
    `, workoutID, userID)

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if len(rows) == 0 || rows[0].WID == 0 {
		return nil, fmt.Errorf("%s: %w", op, sql.ErrNoRows)
	}

	return assembleWorkout(rows)
}

func (s *Storage) GetWorkouts(ctx context.Context, userID int64) ([]*models.Workout, error) {
	const op = "postres.workouts.GetWorkouts"

	var workouts []*models.Workout
	if err := s.db.SelectContext(ctx, &workouts, `
        SELECT id, user_id, template_id, title, started_at, finished_at, created_at
        FROM workouts
        WHERE user_id = $1
        ORDER BY created_at DESC
    `, userID); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return workouts, nil
}

func (s *Storage) DeleteWorkout(ctx context.Context, workoutID, userID int64) error {
	const op = "postgres.workouts.DeleteWorkout"

	res, err := s.db.ExecContext(ctx, `
        DELETE FROM workouts
        WHERE id = $1 AND user_id = $2
    `, workoutID, userID)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("%s: %w", op, sql.ErrNoRows)
	}
	
	return nil
}
