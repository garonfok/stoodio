-- name: CreateSchedule :one
-- Inserts a new schedule and returns its id
INSERT INTO
  schedules.lesson_schedules (
    student_id,
    day_of_week,
    start_time,
    timezone,
    duration_mins,
    lesson_format,
    starts_on
  )
VALUES
  (
    sqlc.arg (student_id),
    sqlc.arg (day_of_week),
    sqlc.arg (start_time),
    sqlc.arg (timezone),
    COALESCE(sqlc.narg (duration_mins)::INT, 60),
    sqlc.arg (lesson_format),
    sqlc.narg (starts_on)
  )
RETURNING
  id;

-- name: SetDefaultOnlineLink :exec
-- Adds a schedule's default online link, or replaces it if there already is one
INSERT INTO
  schedules.default_online_link (schedule_id, link)
VALUES
  (sqlc.arg (schedule_id), sqlc.arg (link))
ON CONFLICT (schedule_id) DO UPDATE
SET
  link = EXCLUDED.link;

-- name: SetDefaultAddress :exec
-- Adds a schedule's default address, or replaces all of it if there already is one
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
ON CONFLICT (schedule_id) DO UPDATE
SET
  address_name = EXCLUDED.address_name,
  line_1 = EXCLUDED.line_1,
  line_2 = EXCLUDED.line_2,
  locality = EXCLUDED.locality,
  administrative_area = EXCLUDED.administrative_area,
  postal_code = EXCLUDED.postal_code;

-- name: CreateLesson :one
-- Inserts a new lesson occurrence and returns its id
INSERT INTO
  schedules.lesson_occurrences (
    schedule_id,
    student_id,
    scheduled_date,
    timezone,
    duration_mins,
    notes,
    lesson_format
  )
VALUES
  (
    sqlc.narg (schedule_id),
    sqlc.arg (student_id),
    sqlc.arg (scheduled_date),
    sqlc.arg (timezone),
    COALESCE(sqlc.narg (duration_mins)::INT, 60),
    sqlc.narg (notes),
    sqlc.arg (lesson_format)
  )
RETURNING
  id;

-- name: CreateGeneratedLesson :one
-- Inserts a lesson generated from a schedule and returns its id.
-- Returns no rows if the schedule already has a lesson for that date
INSERT INTO
  schedules.lesson_occurrences (
    schedule_id,
    student_id,
    scheduled_date,
    timezone,
    duration_mins,
    occurrence_date,
    lesson_format
  )
VALUES
  (
    sqlc.arg (schedule_id)::BIGINT,
    sqlc.arg (student_id),
    sqlc.arg (scheduled_date),
    sqlc.arg (timezone),
    sqlc.arg (duration_mins),
    sqlc.arg (occurrence_date)::DATE,
    sqlc.arg (lesson_format)
  ) ON CONFLICT (schedule_id, occurrence_date)
DO NOTHING
RETURNING
  id;

-- name: SetLessonOnlineLink :exec
-- Adds a lesson's online link, or replaces it if there already is one
INSERT INTO
  schedules.lesson_online_link (lesson_id, link)
VALUES
  (sqlc.arg (lesson_id), sqlc.arg (link))
ON CONFLICT (lesson_id) DO UPDATE
SET
  link = EXCLUDED.link;

-- name: SetLessonAddress :exec
-- Adds a lesson's address, or replaces all of it if there already is one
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
ON CONFLICT (lesson_id) DO UPDATE
SET
  address_name = EXCLUDED.address_name,
  line_1 = EXCLUDED.line_1,
  line_2 = EXCLUDED.line_2,
  locality = EXCLUDED.locality,
  administrative_area = EXCLUDED.administrative_area,
  postal_code = EXCLUDED.postal_code;

-- name: GetLesson :one
-- Retrieves a lesson by its id with its online link and address
SELECT
  *
FROM
  schedules.lesson_details
WHERE
  id = sqlc.arg (id);

-- name: LockLesson :one
-- Locks a lesson until the transaction ends and returns its status, so the
-- status can't change between the service checking it and updating it
SELECT
  status
FROM
  schedules.lesson_occurrences
WHERE
  id = sqlc.arg (id)
  AND deleted_at IS NULL
FOR UPDATE;

-- name: GetUpcomingLesson :one
-- Retrieves the next scheduled lesson after a given time
SELECT
  *
FROM
  schedules.lesson_details
WHERE
  scheduled_date > sqlc.arg (starts_after)
  AND status = 'scheduled'
ORDER BY
  scheduled_date ASC
LIMIT
  1;

-- name: GetUpcomingLessonByStudent :one
-- Retrieves a student's next scheduled lesson after a given time
SELECT
  *
FROM
  schedules.lesson_details
WHERE
  scheduled_date > sqlc.arg (starts_after)
  AND status = 'scheduled'
  AND student_id = sqlc.arg (student_id)
ORDER BY
  scheduled_date ASC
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
  LEFT JOIN schedules.default_address a ON a.schedule_id = s.id
WHERE
  s.id = sqlc.arg (id);

-- name: ListSchedules :many
-- Retrieves everyone's recurring lesson schedules with the default location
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
  LEFT JOIN schedules.default_address a ON a.schedule_id = s.id
ORDER BY
  s.day_of_week,
  s.start_time;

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
  LEFT JOIN schedules.default_address a ON a.schedule_id = s.id
WHERE
  s.student_id = sqlc.arg (student_id)
ORDER BY
  s.day_of_week,
  s.start_time;

-- name: ListLessonsBetween :many
-- Retrieves all lessons happening between two timestamps
SELECT
  *
FROM
  schedules.lesson_details
WHERE
  scheduled_date >= sqlc.arg (starts_at)
  AND scheduled_date < sqlc.arg (ends_at)
ORDER BY
  scheduled_date ASC;

-- name: ListLessonsByStudent :many
-- Retrieves all of a student's lessons, newest first
SELECT
  *
FROM
  schedules.lesson_details
WHERE
  student_id = sqlc.arg (student_id)
ORDER BY
  scheduled_date DESC,
  id DESC;

-- name: LockSchedule :one
-- Locks a schedule until the transaction ends, so two changes to the same
-- schedule can't both move its lessons
SELECT
  id
FROM
  schedules.lesson_schedules
WHERE
  id = sqlc.arg (id)
FOR UPDATE;

-- name: ListGeneratedLessons :many
-- Retrieves and locks the lessons generated from a schedule for a given date
-- onwards, including deleted ones
SELECT
  *
FROM
  schedules.lesson_occurrences
WHERE
  schedule_id = sqlc.arg (schedule_id)::BIGINT
  AND occurrence_date >= sqlc.arg (first_date)::DATE
ORDER BY
  occurrence_date
FOR UPDATE;

-- name: ListLessonsBySchedule :many
-- Retrieves a schedule's lessons with a given status, from a given time onwards
SELECT
  *
FROM
  schedules.lesson_details
WHERE
  schedule_id = sqlc.arg (schedule_id)::BIGINT
  AND scheduled_date >= sqlc.arg (starts_from)
  AND status = sqlc.arg (lesson_status)::schedules.lesson_status
ORDER BY
  scheduled_date ASC;

-- name: ListScheduledLessonsBefore :many
-- Retrieves lessons that are still scheduled and started before a given time
SELECT
  *
FROM
  schedules.lesson_details
WHERE
  scheduled_date < sqlc.arg (starts_before)
  AND status = 'scheduled'
ORDER BY
  scheduled_date ASC;

-- name: ListGeneratedSlots :many
-- Retrieves the dates that already have a lesson from a schedule, or had one that
-- was deleted, from a given date onwards
SELECT
  schedule_id::BIGINT AS schedule_id,
  occurrence_date::DATE AS occurrence_date
FROM
  schedules.lesson_occurrences
WHERE
  schedule_id IS NOT NULL
  AND occurrence_date >= sqlc.arg (first_date)::DATE;

-- name: UpdateSchedule :exec
-- Updates a schedule. Null leaves a field as it is
UPDATE schedules.lesson_schedules
SET
  day_of_week = COALESCE(sqlc.narg (day_of_week), day_of_week),
  start_time = COALESCE(sqlc.narg (start_time), start_time),
  timezone = COALESCE(sqlc.narg (timezone), timezone),
  duration_mins = COALESCE(sqlc.narg (duration_mins), duration_mins),
  lesson_format = COALESCE(sqlc.narg (lesson_format), lesson_format),
  stops_on = COALESCE(sqlc.narg (stops_on), stops_on)
WHERE
  id = sqlc.arg (id);

-- name: UpdateLesson :exec
-- Updates a lesson. Null leaves a field as it is, except for notes, which can be
-- cleared
UPDATE schedules.lesson_occurrences
SET
  scheduled_date = COALESCE(sqlc.narg (scheduled_date), scheduled_date),
  duration_mins = COALESCE(sqlc.narg (duration_mins), duration_mins),
  status = COALESCE(sqlc.narg (status), status),
  lesson_format = COALESCE(sqlc.narg (lesson_format), lesson_format),
  notes = CASE
    WHEN sqlc.arg (update_notes)::BOOLEAN THEN sqlc.narg (notes)::TEXT
    ELSE notes
  END
WHERE
  id = sqlc.arg (id);

-- name: UpdateLessonStatusByStudent :execrows
-- Changes the status of a student's lessons from a given time onwards, for
-- lessons that currently have from_status
UPDATE schedules.lesson_occurrences
SET
  status = sqlc.arg (to_status)::schedules.lesson_status
WHERE
  student_id = sqlc.arg (student_id)
  AND scheduled_date >= sqlc.arg (starts_from)
  AND status = sqlc.arg (from_status)::schedules.lesson_status
  AND deleted_at IS NULL;

-- name: UpdateLessonStatusBySchedule :execrows
-- Changes the status of a schedule's lessons from a given time onwards, for
-- lessons that currently have from_status
UPDATE schedules.lesson_occurrences
SET
  status = sqlc.arg (to_status)::schedules.lesson_status
WHERE
  schedule_id = sqlc.arg (schedule_id)::BIGINT
  AND scheduled_date >= sqlc.arg (starts_from)
  AND status = sqlc.arg (from_status)::schedules.lesson_status
  AND deleted_at IS NULL;

-- name: UpdateGeneratedLesson :exec
-- Moves a generated lesson to a new slot, time, timezone, length and format
UPDATE schedules.lesson_occurrences
SET
  occurrence_date = sqlc.arg (occurrence_date)::DATE,
  scheduled_date = sqlc.arg (scheduled_date),
  timezone = sqlc.arg (timezone),
  duration_mins = sqlc.arg (duration_mins),
  lesson_format = sqlc.arg (lesson_format)
WHERE
  id = sqlc.arg (id);

-- name: DeleteSchedule :one
-- Removes a schedule from the database
DELETE FROM schedules.lesson_schedules
WHERE
  id = sqlc.arg (id)
RETURNING
  id;

-- name: DeleteLesson :one
-- Marks a lesson as deleted. The row stays, so its schedule doesn't create the
-- lesson again
UPDATE schedules.lesson_occurrences
SET
  deleted_at = CURRENT_TIMESTAMP
WHERE
  id = sqlc.arg (id)
  AND deleted_at IS NULL
RETURNING
  id;
