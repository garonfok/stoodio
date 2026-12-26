-- +goose Up
-- The timezone a lesson happens in, like lesson_schedules.timezone.
-- scheduled_date is an exact moment, so it can't say what day it was locally.
-- Existing lessons get their schedule's timezone, or Los Angeles without one
ALTER TABLE schedules.lesson_occurrences
ADD COLUMN timezone TEXT NOT NULL DEFAULT 'America/Los_Angeles';

UPDATE schedules.lesson_occurrences o
SET
  timezone = s.timezone
FROM
  schedules.lesson_schedules s
WHERE
  s.id = o.schedule_id
  AND s.timezone <> o.timezone;

ALTER TABLE schedules.lesson_occurrences
ALTER COLUMN timezone DROP DEFAULT;

DROP VIEW schedules.lesson_details;

CREATE VIEW schedules.lesson_details AS
SELECT
  o.id,
  o.schedule_id,
  o.student_id,
  o.scheduled_date,
  o.timezone,
  o.status,
  o.notes,
  o.lesson_format,
  o.created_at,
  o.updated_at,
  l.link AS online_link,
  a.address_name,
  a.line_1 AS address_line_1,
  a.line_2 AS address_line_2,
  a.locality AS address_locality,
  a.administrative_area AS address_admin_area,
  a.postal_code AS address_postal_code
FROM
  schedules.lesson_occurrences o
  LEFT JOIN schedules.lesson_online_link l ON l.lesson_id = o.id
  LEFT JOIN schedules.lesson_address a ON a.lesson_id = o.id;

-- +goose Down
DROP VIEW schedules.lesson_details;

ALTER TABLE schedules.lesson_occurrences
DROP COLUMN timezone;

CREATE VIEW schedules.lesson_details AS
SELECT
  o.id,
  o.schedule_id,
  o.student_id,
  o.scheduled_date,
  o.status,
  o.notes,
  o.lesson_format,
  o.created_at,
  o.updated_at,
  l.link AS online_link,
  a.address_name,
  a.line_1 AS address_line_1,
  a.line_2 AS address_line_2,
  a.locality AS address_locality,
  a.administrative_area AS address_admin_area,
  a.postal_code AS address_postal_code
FROM
  schedules.lesson_occurrences o
  LEFT JOIN schedules.lesson_online_link l ON l.lesson_id = o.id
  LEFT JOIN schedules.lesson_address a ON a.lesson_id = o.id;
