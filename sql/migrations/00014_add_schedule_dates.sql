-- +goose Up
-- When a weekly schedule runs. stops_on is the first day without a lesson.
-- NULL means it has always run, or that it hasn't been stopped
ALTER TABLE schedules.lesson_schedules
ADD COLUMN starts_on DATE,
ADD COLUMN stops_on DATE;

-- +goose Down
ALTER TABLE schedules.lesson_schedules
DROP COLUMN starts_on,
DROP COLUMN stops_on;
