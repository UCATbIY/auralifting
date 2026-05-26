-- Шаблон тренировки (план)
CREATE TABLE workout_templates (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT REFERENCES users(sso_user_id),
    title      TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Упражнения в шаблоне
CREATE TABLE template_exercises (
    id          BIGSERIAL PRIMARY KEY,
    template_id BIGINT REFERENCES workout_templates(id) ON DELETE CASCADE,
    exercise_id BIGINT REFERENCES exercises(id),
    order_num   INT NOT NULL
);

-- Плановые подходы
CREATE TABLE template_sets (
    id                  BIGSERIAL PRIMARY KEY,
    template_exercise_id BIGINT REFERENCES template_exercises(id) ON DELETE CASCADE,
    reps                INT NOT NULL,
    weight              NUMERIC NOT NULL,
    order_num           INT NOT NULL
);

-- Фактическая тренировка
CREATE TABLE workouts (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT REFERENCES users(sso_user_id),
    template_id BIGINT REFERENCES workout_templates(id), -- NULL если без плана
    title       TEXT NOT NULL,
    started_at  TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- Фактические упражнения
CREATE TABLE workout_exercises (
    id          BIGSERIAL PRIMARY KEY,
    workout_id  BIGINT REFERENCES workouts(id) ON DELETE CASCADE,
    exercise_id BIGINT REFERENCES exercises(id),
    order_num   INT NOT NULL
);

-- Фактические подходы
CREATE TABLE workout_sets (
    id                   BIGSERIAL PRIMARY KEY,
    workout_exercise_id  BIGINT REFERENCES workout_exercises(id) ON DELETE CASCADE,
    reps                 INT NOT NULL,
    weight               NUMERIC NOT NULL,
    order_num            INT NOT NULL,
    is_completed         BOOLEAN DEFAULT FALSE -- не выполнил подход → false
);

CREATE INDEX idx_workouts_user ON workouts(user_id);
CREATE INDEX idx_templates_user ON workout_templates(user_id);
CREATE INDEX idx_workout_exercises_workout ON workout_exercises(workout_id);
CREATE INDEX idx_template_exercises_template ON template_exercises(template_id);