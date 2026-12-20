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
  (
    sqlc.arg (student_id),
    sqlc.arg (day_of_week),
    sqlc.arg (start_time),
    sqlc.arg (timezone),
    COALESCE(
      sqlc.narg (duration),
      60
    ),
    sqlc.arg (lesson_format)
  )
RETURNING
  *;

-- name: CreateDefaultOnlineMeetingLink :one
-- Inserts a new default online link and returns the created record
INSERT INTO
  schedules.default_online_link (schedule_id, link)
VALUES
  (sqlc.arg (schedule_id), sqlc.arg (link))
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
  (
    sqlc.arg (schedule_id),
    sqlc.narg (address_name),
    sqlc.arg (line_1),
    sqlc.narg (line_2),
    sqlc.arg (locality),
    sqlc.arg (administrative_area),
    sqlc.narg (postal_code)
  )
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
  (
    sqlc.narg (schedule_id),
    sqlc.arg (student_id),
    sqlc.arg (scheduled_date),
    COALESCE(
      sqlc.narg (status)::payments.payment_status,
      'scheduled'
    ),
    sqlc.narg (notes),
    sqlc.arg (lesson_format)
  )
RETURNING
  *;

-- name: CreateLessonOnlineMeetingLink :one
-- Inserts a new online link and returns the created record
INSERT INTO
  schedules.lesson_online_link (lesson_id, link)
VALUES
  (sqlc.arg (lesson_id), sqlc.arg (link))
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
  (
    sqlc.arg (lesson_id),
    sqlc.narg (address_name),
    sqlc.arg (line_1),
    sqlc.narg (line_2),
    sqlc.arg (locality),
    sqlc.arg (administrative_area),
    sqlc.narg (postal_code)
  )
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
  o.scheduled_date > sqlc.arg (
    after
  )
  AND o.status = 'scheduled'
ORDER BY
  o.scheduled_date ASC
LIMIT
  1;

-- name: GetUpcomingLessonByStudent :one
-- Retrieves the single most upcoming lesson by student id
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
  o.scheduled_date > sqlc.arg (
    after
  )
  AND o.status = 'scheduled'
  AND o.student_id = sqlc.arg (student_id)
ORDER BY
  o.scheduled_date ASC
LIMIT
  1;

-- name: GetSchedule :one
-- Retrieves a recurring lesson schedule with the default location
SELECT
  s.*,
  l.link AS default_online_link,
  a.address_name,
  a.line_1 AS address_line_1,
  a.line_2 AS address_line_2,
  a.locality AS address_locality,
  a.administrative_area AS address_admin_area,
  a.postal_code AS address_postal_code
FROM
  schedules.lesson_schedules s
  LEFT JOIN schedules.default_online_link l ON l.schedule_id = s.id
  LEFT JOIN schedules.default_address l ON a.schedule_id = s.id
WHERE
  s.id = sqlc.arg (id);

-- name: ListSchedulesByStudent :many
-- Retrieves a student's recurring lesson schedules with the default location
SELECT
  s.*,
  l.link AS default_online_link,
  a.address_name,
  a.line_1 AS address_line_1,
  a.line_2 AS address_line_2,
  a.locality AS address_locality,
  a.administrative_area AS address_admin_area,
  a.postal_code AS address_postal_code
FROM
  schedules.lesson_schedules s
  LEFT JOIN schedules.default_online_link l ON l.schedule_id = s.id
  LEFT JOIN schedules.default_address l ON a.schedule_id = s.id
WHERE
  s.student_id = sqlc.arg (student_id)
ORDER BY
  s.day_of_week,
  s.start_time;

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
  o.scheduled_date >= sqlc.arg (starts_at)
  AND o.scheduled_date < sqlc.arg (ends_at)
ORDER BY
  o.scheduled_date ASC;

-- name: UpdateSchedule :one
-- Updates a schedule and returns the updated record
UPDATE schedules.lesson_schedules
SET
  day_of_week = CASE
    WHEN sqlc.arg (update_dow)::BOOLEAN THEN sqlc.arg (day_of_week)::schedules.day_of_week
    ELSE day_of_week
  END,
  start_time = CASE
    WHEN sqlc.arg (update_start_time)::BOOLEAN THEN sqlc.arg (start_time)::TIME
    ELSE start_time
  END,
  timezone = CASE
    WHEN sqlc.arg (update_timezone)::BOOLEAN THEN sqlc.arg (timezone)::TEXT
    ELSE timezone
  END,
  duration_mins = CASE
    WHEN sqlc.arg (update_duration_mins)::BOOLEAN THEN sqlc.arg (duration_mins)::INT
    ELSE duration_mins
  END,
  lesson_format = CASE
    WHEN sqlc.arg (update_lesson_format)::BOOLEAN THEN sqlc.arg (lesson_format)::schedules.lesson_format
    ELSE lesson_format
  END
WHERE
  id = sqlc.arg (id)
RETURNING
  *;

-- name: UpdateDefaultOnlineMeetingLink :one
-- Updates a default online meeting link and returns the updated record
UPDATE schedules.default_online_link
SET
  link = sqlc.arg (link)
WHERE
  schedule_id = sqlc.arg (schedule_id)
RETURNING
  *;

-- name: UpdateDefaultAddress :one
-- Updates a default address and returns the updated record
UPDATE schedules.default_address
SET
  link = sqlc.arg (link)
WHERE
  address = sqlc.arg (address)
RETURNING
  *;

-- name: UpdateLessonOnlineMeetingLink :one
-- Updates an online meeting link and returns the updated record
UPDATE schedules.lesson_online_link
SET
  link = sqlc.arg (link)
WHERE
  lesson_id = sqlc.arg (lesson_id)
RETURNING
  *;

-- name: UpdateLessonAddress :one
-- Updates a lesson's address and returns the updated record
UPDATE schedules.lesson_address
SET
  address_name = CASE
    WHEN sqlc.arg (update_address_name)::BOOLEAN THEN sqlc.narg (address_name)::TEXT
    ELSE address_name
  END,
  line_1 = CASE
    WHEN sqlc.arg (update_line_1)::BOOLEAN THEN sqlc.arg (line_1)::TEXT
    ELSE line_1
  END,
  line_2 = CASE
    WHEN sqlc.arg (update_line_2)::BOOLEAN THEN sqlc.narg (line_2)::TEXT
    ELSE line_2
  END,
  locality = CASE
    WHEN sqlc.arg (update_locality)::BOOLEAN THEN sqlc.arg (locality)::TEXT
    ELSE locality
  END,
  administrative_area = CASE
    WHEN sqlc.arg (update_administrative_area)::BOOLEAN THEN sqlc.arg (administrative_area)::CHAR(2)
    ELSE administrative_area
  END,
  postal_code = CASE
    WHEN sqlc.arg (update_postal_code)::BOOLEAN THEN sqlc.narg (postal_code)::TEXT
    ELSE postal_code
  END
WHERE
  lesson_id = sqlc.arg (lesson_id)
RETURNING
  *;

-- name: UpdateLesson :one
-- Updates a lesson occurrence and returns the updated record
UPDATE schedules.lesson_occurrences
SET
  schedule_id = CASE
    WHEN sqlc.arg (update_schedule_id)::BOOLEAN THEN sqlc.narg (schedule_id)::BIGINT
    ELSE schedule_id
  END,
  scheduled_date = CASE
    WHEN sqlc.arg (update_scheduled_date)::BOOLEAN THEN sqlc.arg (scheduled_date)::TIMESTAMPTZ
    ELSE scheduled_date
  END,
  status = CASE
    WHEN sqlc.arg (update_status)::BOOLEAN THEN sqlc.arg (status)::schedules.lesson_status
    ELSE status
  END,
  notes = CASE
    WHEN sqlc.arg (update_notes)::BOOLEAN THEN sqlc.narg (notes)::TEXT
    ELSE notes
  END,
  lesson_format = CASE
    WHEN sqlc.arg (update_lesson_format)::BOOLEAN THEN sqlc.arg (lesson_format)::schedules.lesson_format
    ELSE lesson_format
  END
WHERE
  id = sqlc.arg (id)
RETURNING
  *;

-- name: DeleteSchedule :execrows
-- Removes a schedule from the database
DELETE FROM schedules.lesson_schedules
WHERE
  id = sqlc.arg (id);

-- name: DeleteLesson :execrows
-- Removes a lesson from the database
DELETE FROM schedules.lesson_occurrences
WHERE
  id = sqlc.arg (id);
