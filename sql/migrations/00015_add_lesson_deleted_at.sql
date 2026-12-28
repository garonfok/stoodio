-- +goose Up
-- Set when a lesson that was added by mistake is deleted. The row stays because
-- it holds its schedule's date. Without it, the lesson would be created again
ALTER TABLE schedules.lesson_occurrences
ADD COLUMN deleted_at TIMESTAMPTZ;

DROP VIEW schedules.lesson_details;

-- A lesson with its online link and address, if it has them. Leaves out deleted
-- lessons
CREATE VIEW schedules.lesson_details AS
SELECT
  o.id,
  o.schedule_id,
  o.student_id,
  o.scheduled_date,
  o.occurrence_date,
  o.timezone,
  o.duration_mins,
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
  LEFT JOIN schedules.lesson_address a ON a.lesson_id = o.id
WHERE
  o.deleted_at IS NULL;

-- +goose Down
DROP VIEW schedules.lesson_details;

-- Otherwise they would show up again
DELETE FROM schedules.lesson_occurrences
WHERE
  deleted_at IS NOT NULL;

ALTER TABLE schedules.lesson_occurrences
DROP COLUMN deleted_at;

CREATE VIEW schedules.lesson_details AS
SELECT
  o.id,
  o.schedule_id,
  o.student_id,
  o.scheduled_date,
  o.timezone,
  o.duration_mins,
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
