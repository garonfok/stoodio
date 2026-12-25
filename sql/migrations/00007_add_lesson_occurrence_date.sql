-- +goose Up
-- The date a lesson was generated for, in its schedule's timezone. It never
-- changes, even when the lesson is rescheduled. NULL for one-off lessons
ALTER TABLE schedules.lesson_occurrences
ADD COLUMN occurrence_date DATE;

-- One lesson per schedule per date. One-off lessons are NULL, so they never clash
ALTER TABLE schedules.lesson_occurrences
ADD CONSTRAINT lesson_occurrences_schedule_date_unique UNIQUE (schedule_id, occurrence_date);

-- +goose Down
ALTER TABLE schedules.lesson_occurrences
DROP CONSTRAINT lesson_occurrences_schedule_date_unique;

ALTER TABLE schedules.lesson_occurrences
DROP COLUMN occurrence_date;
