-- name: CreateSchedule :one
-- Inserts a new schedule and returns the created record
INSERT INTO
  schedules.lesson_schedules (
    student_id,
    day_of_week,
    start_time,
    timezone,
    duration_mins,
    lesson_format
  )
VALUES
  ($1, $2, $3, $4, $5, $6)
RETURNING
  *;

-- name: CreateDefaultOnlineMeetingLink :one
-- Inserts a new default online link and returns the created record
INSERT INTO
  schedules.default_online_link (schedule_id, link)
VALUES
  ($1, $2)
RETURNING
  *;

-- name: CreateDefaultAddress :one
-- Inserts a new default address and returns the created record
INSERT INTO
  schedules.default_address (
    schedule_id,
    address_name,
    line_1,
    line_2,
    locality,
    administrative_area,
    postal_code
  )
VALUES
  ($1, $2, $3, $4, $5, $6, $7)
RETURNING
  *;

-- name: CreateLesson :one
-- Inserts a new lesson occurrence and returns the created record
INSERT INTO
  schedules.lesson_occurrences (
    schedule_id,
    student_id,
    scheduled_date,
    status,
    notes,
    lesson_format
  )
VALUES
  ($1, $2, $3, $4, $5, $6)
RETURNING
  *;

-- name: CreateLessonOnlineMeetingLink :one
-- Inserts a new online link and returns the created record
INSERT INTO
  schedules.lesson_online_link (lesson_id, link)
VALUES
  ($1, $2)
RETURNING
  *;

-- name: CreateLessonAddress :one
-- Inserts a new address and returns the created record
INSERT INTO
  schedules.lesson_address (
    lesson_id,
    address_name,
    line_1,
    line_2,
    locality,
    administrative_area,
    postal_code
  )
VALUES
  ($1, $2, $3, $4, $5, $6, $7)
RETURNING
  *;

-- name: GetUpcomingLesson :one
-- Retrieves the single most upcoming lesson
SELECT
  o.*,
  l.link AS online_link,
  a.address_name,
  a.line_1 AS address_line_1,
  a.line_2 AS address_line_2,
  a.locality AS address_locality,
  a.administrative_area AS address_admin_area,
  a.postal_code AS address_postal_code
FROM
  schedules.lesson_occurrences o
  LEFT JOIN schedules.lesson_online_link l ON o.id = l.lesson_id
  LEFT JOIN schedules.lesson_address a ON o.id = a.lesson_id
WHERE
  o.scheduled_date > CURRENT_TIMESTAMP
  AND o.status = 'scheduled'
ORDER BY
  o.scheduled_date ASC
LIMIT
  1;

-- name: ListLessonsBetween :many
-- Retrieves all lessons happening between two timestamps
SELECT
  o.*,
  l.link AS online_link,
  a.address_name,
  a.line_1 AS address_line_1,
  a.line_2 AS address_line_2,
  a.locality AS address_locality,
  a.administrative_area AS address_admin_area,
  a.postal_code AS address_postal_code
FROM
  schedules.lesson_occurrences o
  LEFT JOIN schedules.lesson_online_link l ON o.id = l.lesson_id
  LEFT JOIN schedules.lesson_address a ON o.id = a.lesson_id
WHERE
  o.scheduled_date >= sqlc.arg ('starts_at')
  AND o.scheduled_date < sqlc.arg ('ends_at')
ORDER BY
  o.scheduled_date ASC;

-- name: UpdateSchedule :one
-- Updates a schedule and returns the updated record
UPDATE schedules.lesson_schedules
SET
  day_of_week = CASE
    WHEN sqlc.arg ('update_dow')::boolean THEN sqlc.arg ('day_of_week')::schedules.day_of_week
    ELSE day_of_week
  END,
  start_time = CASE
    WHEN sqlc.arg ('update_start_time')::boolean THEN sqlc.arg ('start_time')::time
    ELSE start_time
  END,
  timezone = CASE
    WHEN sqlc.arg ('update_timezone')::boolean THEN sqlc.arg ('timezone')::text
    ELSE timezone
  END,
  duration_mins = CASE
    WHEN sqlc.arg ('update_duration_mins')::boolean THEN sqlc.arg ('duration_mins')::int
    ELSE duration_mins
  END,
  lesson_format = CASE
    WHEN sqlc.arg ('update_lesson_format')::boolean THEN sqlc.arg ('lesson_format')::schedules.lesson_format
    ELSE lesson_format
  END
WHERE
  id = sqlc.arg (id)
RETURNING
  *;

-- name: UpdateOnlineMeetingLink :one
-- Updates an online meeting link
UPDATE schedules.lesson_online_link
SET
  link = $2
WHERE
  lesson_id = $1
RETURNING
  *;

-- name: UpdateLessonAddress :one
-- Updates a lesson's address and returns the updated record
UPDATE schedules.lesson_address
SET
  address_name = CASE
    WHEN sqlc.arg ('update_address_name')::boolean THEN sqlc.narg ('address_name')::text
    ELSE address_name
  END,
  line_1 = CASE
    WHEN sqlc.arg ('update_line_1')::BOOLEAN THEN sqlc.arg ('line_1')::TEXT
    ELSE line_1
  END,
  line_2 = CASE
    WHEN sqlc.arg ('update_line_2')::BOOLEAN THEN sqlc.narg ('line_2')::TEXT
    ELSE line_2
  END,
  locality = CASE
    WHEN sqlc.arg ('update_locality')::BOOLEAN THEN sqlc.arg ('locality')::TEXT
    ELSE locality
  END,
  administrative_area = CASE
    WHEN sqlc.arg ('update_administrative_area')::BOOLEAN THEN sqlc.arg ('administrative_area')::CHAR(2)
    ELSE administrative_area
  END,
  postal_code = CASE
    WHEN sqlc.arg ('update_postal_code')::BOOLEAN THEN sqlc.narg ('postal_code')::TEXT
    ELSE postal_code
  END
WHERE
  lesson_id = sqlc.arg ('lesson_id')
RETURNING
  *;

-- name: UpdateLesson :one
-- Updates a lesson occurence and returns the updated record
UPDATE schedules.lesson_occurrences
SET
  schedule_id = CASE
    WHEN sqlc.arg ('update_schedule_id')::BOOLEAN THEN sqlc.narg ('schedule_id')::BIGINT
    ELSE schedule_id
  END,
  scheduled_date = CASE
    WHEN sqlc.arg ('update_scheduled_date')::BOOLEAN THEN sqlc.arg ('scheduled_date')::TIMESTAMPTZ
    ELSE scheduled_date
  END,
  status = CASE
    WHEN sqlc.arg ('update_status')::BOOLEAN THEN sqlc.arg ('status')::schedules.lesson_status
    ELSE status
  END,
  notes = CASE
    WHEN sqlc.arg ('update_notes')::BOOLEAN THEN sqlc.narg ('notes')::TEXT
    ELSE notes
  END,
  lesson_format = CASE
    WHEN sqlc.arg ('update_lesson_format')::BOOLEAN THEN sqlc.arg ('lesson_format')::schedules.lesson_format
    ELSE lesson_format
  END
WHERE
  id = sqlc.arg ('id')
RETURNING
  *;

-- name: DeleteSchedule :execrows
-- Removes a schedule from the database
DELETE FROM schedules.lesson_schedules
WHERE
  id = $1;

-- name: DeleteLesson :execrows
-- Removes a lesson from the database
DELETE FROM schedules.lesson_occurrences
WHERE
  id = $1;
