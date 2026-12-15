-- name: CreateStudent :one
-- Inserts a new student and returns the created record
INSERT INTO
  students.students (first_name, last_name, instrument, email)
VALUES
  (
    sqlc.arg (first_name),
    sqlc.arg (last_name),
    sqlc.arg (instrument),
    sqlc.arg (email)
  )
RETURNING
  id,
  first_name,
  last_name,
  instrument,
  email,
  created_at;

-- name: CreateStudentStatus :one
-- Inserts a new student status and returns the created record
INSERT INTO
  students.student_status_history (student_id, is_active)
VALUES
  (sqlc.arg (student_id), sqlc.arg (is_active))
RETURNING
  *;

-- name: CreateParent :one
-- Inserts a new parent and returns the created record
INSERT INTO
  students.parents (first_name, last_name, email, phone_number)
VALUES
  (
    sqlc.arg (first_name),
    sqlc.arg (last_name),
    sqlc.arg (email),
    sqlc.arg (phone_number)
  )
RETURNING
  *;

-- name: CreateStudentParent :exec
-- Inserts a new student_parent
INSERT INTO
  students.students_parents (student_id, parent_id)
VALUES
  (sqlc.arg (student_id), sqlc.arg (parent_id));

-- name: GetStudent :one
-- Retrieves a single active student by ID
SELECT
  s.id,
  s.first_name,
  s.last_name,
  s.instrument,
  s.email,
  s.created_at,
  COALESCE(sh.is_active, TRUE) AS is_active
FROM
  students.students s
  LEFT JOIN LATERAL (
    SELECT
      is_active
    FROM
      students.student_status_history
    WHERE
      student_id = s.id
    ORDER BY
      created_at DESC,
      id DESC
    LIMIT
      1
  ) sh ON TRUE
WHERE
  s.id = sqlc.arg (id)
  AND s.deleted_at IS NULL;

-- name: GetStudentStatus :one
-- Retrieves the status of a student
SELECT
  *
FROM
  students.student_status_history
WHERE
  student_id = sqlc.arg (student_id)
ORDER BY
  created_at DESC,
  id DESC
LIMIT
  1;

-- name: GetParentsByStudentID :many
-- Retrieves parents for a specific student
SELECT
  p.id,
  p.first_name,
  p.last_name,
  p.email,
  p.phone_number
FROM
  students.parents p
  JOIN students.students_parents sp ON p.id = sp.parent_id
WHERE
  sp.student_id = sqlc.arg (student_id);

-- name: GetStudents :many
-- Retrieves all students ordered by name, grouped by active status
SELECT
  s.id,
  s.first_name,
  s.last_name,
  s.instrument,
  s.email,
  COALESCE(sh.is_active, TRUE) AS is_active
FROM
  students.students s
  LEFT JOIN LATERAL (
    SELECT
      is_active
    FROM
      students.student_status_history
    WHERE
      student_id = s.id
    ORDER BY
      created_at DESC,
      id DESC
    LIMIT
      1
  ) sh ON TRUE
WHERE
  s.deleted_at IS NULL
ORDER BY
  COALESCE(sh.is_active, TRUE) DESC,
  s.last_name ASC NULLS LAST,
  s.first_name ASC;

-- name: GetDeletedStudents :many
-- For an undo / archive view; only soft-deleted students
SELECT
  id,
  first_name,
  last_name,
  instrument,
  email,
  created_at,
  deleted_at
FROM
  students.students
WHERE
  deleted_at IS NOT NULL
ORDER BY
  deleted_at DESC;

-- name: UpdateStudent :one
-- Updates a student's information and returns the updated record
UPDATE students.students
SET
  first_name = CASE
    WHEN sqlc.arg ('update_first_name')::boolean THEN sqlc.arg ('first_name')::text
    ELSE first_name
  END,
  last_name = CASE
    WHEN sqlc.arg ('update_last_name')::boolean THEN sqlc.narg ('last_name')::text
    ELSE last_name
  END,
  instrument = CASE
    WHEN sqlc.arg ('update_instrument')::boolean THEN sqlc.arg ('instrument')::text
    ELSE instrument
  END,
  email = CASE
    WHEN sqlc.arg ('update_email')::boolean THEN sqlc.narg ('email')::text
    ELSE email
  END
WHERE
  id = sqlc.arg (id)
  AND deleted_at IS NULL
RETURNING
  id,
  first_name,
  last_name,
  instrument,
  email,
  created_at;

-- name: DeleteStudent :one
-- Soft-deletes a student; schedules and payments keep resolvable soft links
UPDATE students.students
SET
  deleted_at = CURRENT_TIMESTAMP
WHERE
  id = sqlc.arg (id)
  AND deleted_at IS NULL
RETURNING
  id,
  deleted_at;

-- name: RestoreStudent :one
-- Reverses a soft delete; returns nothing if the student wasn't deleted
UPDATE students.students
SET
  deleted_at = NULL
WHERE
  id = sqlc.arg (id)
  AND deleted_at IS NOT NULL
RETURNING
  id,
  first_name,
  last_name,
  instrument,
  email,
  created_at;

-- name: UpdateParent :one
-- Updates a parent's information and returns the updated record
UPDATE students.parents
SET
  first_name = CASE
    WHEN sqlc.arg ('update_first_name')::boolean THEN sqlc.arg ('first_name')::text
    ELSE first_name
  END,
  last_name = CASE
    WHEN sqlc.arg ('update_last_name')::boolean THEN sqlc.narg ('last_name')::text
    ELSE last_name
  END,
  email = CASE
    WHEN sqlc.arg ('update_email')::boolean THEN sqlc.narg ('email')::text
    ELSE email
  END,
  phone_number = CASE
    WHEN sqlc.arg ('update_phone_number')::boolean THEN sqlc.narg ('phone_number')::text
    ELSE phone_number
  END
WHERE
  id = sqlc.arg (id)
RETURNING
  id,
  first_name,
  last_name,
  email,
  phone_number;

-- name: DeleteStudentParent :one
-- Unlinks a parent from a student, removing the parent if no other student references them
-- Returns the number of links removed
WITH
  unlinked AS (
    DELETE FROM students.students_parents AS link
    WHERE
      link.student_id = sqlc.arg (student_id)
      AND link.parent_id = sqlc.arg (parent_id)
    RETURNING
      link.parent_id
  ),
  orphaned AS (
    DELETE FROM students.parents p USING unlinked u
    WHERE
      p.id = u.parent_id
      AND NOT EXISTS (
        SELECT
          1
        FROM
          students.students_parents sp
        WHERE
          sp.parent_id = u.parent_id
          AND sp.student_id <> sqlc.arg (student_id)
      )
  )
SELECT
  count(*)
FROM
  unlinked;
