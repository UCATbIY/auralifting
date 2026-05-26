DROP TABLE workout_templates;
DROP TABLE template_exercises;
DROP TABLE template_sets;
DROP TABLE workouts;
DROP TABLE workout_exercises;
DROP TABLE workout_sets;

DROP INDEX idx_workouts_user ON workouts(user_id);
DROP INDEX idx_templates_user ON workout_templates(user_id);
DROP INDEX idx_workout_exercises_workout ON workout_exercises(workout_id);
DROP INDEX idx_template_exercises_template ON template_exercises(template_id);