-- name: CreateStudent :one
-- Inserts a new student and returns its id
INSERT INTO
  students.students (
    first_name,
    last_name,
    instrument,
    email,
    phone_number,
    notes
  )
VALUES
  (
    sqlc.arg (first_name),
    sqlc.arg (last_name),
    sqlc.arg (instrument),
    sqlc.arg (email),
    sqlc.arg (phone_number),
    sqlc.arg (notes)
  )
RETURNING
  id;

-- name: CreateStudentStatus :one
-- Inserts a new student status and returns the created record
INSERT INTO
  students.student_status_history (student_id, is_active)
VALUES
  (sqlc.arg (student_id), sqlc.arg (is_active))
RETURNING
  student_id,
  is_active,
  created_at;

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
-- Retrieves a single non-deleted student by ID
SELECT
  s.id,
  s.first_name,
  s.last_name,
  s.instrument,
  s.email,
  s.phone_number,
  s.notes,
  s.created_at,
  cs.is_active
FROM
  students.students s
  INNER JOIN students.current_status cs ON cs.student_id = s.id
WHERE
  s.id = sqlc.arg (id)
  AND s.deleted_at IS NULL;

-- name: ListParentsByStudent :many
-- Retrieves parents for a specific student, primary contact first
SELECT
  p.*
FROM
  students.parents p
  JOIN students.students_parents sp ON p.id = sp.parent_id
WHERE
  sp.student_id = sqlc.arg (student_id)
ORDER BY
  sp.sort_order,
  sp.parent_id;

-- name: ListParents :many
-- Retrieves every student's parents, each student's primary contact first
SELECT
  sp.student_id,
  p.*
FROM
  students.parents p
  JOIN students.students_parents sp ON p.id = sp.parent_id
ORDER BY
  sp.student_id,
  sp.sort_order,
  sp.parent_id;

-- name: SetParentOrder :exec
-- Puts a student's parents in the same order as the given ids
UPDATE students.students_parents
SET
  sort_order = array_position(sqlc.arg (parent_ids)::UUID[], parent_id)
WHERE
  student_id = sqlc.arg (student_id)
  AND parent_id = ANY (sqlc.arg (parent_ids)::UUID[]);

-- name: ListStudents :many
-- Retrieves all students ordered by name, grouped by active status
SELECT
  s.id,
  s.first_name,
  s.last_name,
  s.instrument,
  s.email,
  s.phone_number,
  s.notes,
  s.created_at,
  cs.is_active
FROM
  students.students s
  INNER JOIN students.current_status cs ON cs.student_id = s.id
WHERE
  s.deleted_at IS NULL
ORDER BY
  is_active DESC,
  s.last_name ASC NULLS LAST,
  s.first_name ASC;

-- name: UpdateStudent :one
-- Updates a student's information. Null leaves a required field as it is
UPDATE students.students
SET
  first_name = COALESCE(sqlc.narg (first_name), first_name),
  last_name = CASE
    WHEN sqlc.arg (update_last_name)::BOOLEAN THEN sqlc.narg (last_name)::TEXT
    ELSE last_name
  END,
  instrument = COALESCE(sqlc.narg (instrument), instrument),
  email = CASE
    WHEN sqlc.arg (update_email)::BOOLEAN THEN sqlc.narg (email)::TEXT
    ELSE email
  END,
  phone_number = CASE
    WHEN sqlc.arg (update_phone_number)::BOOLEAN THEN sqlc.narg (phone_number)::TEXT
    ELSE phone_number
  END,
  notes = CASE
    WHEN sqlc.arg (update_notes)::BOOLEAN THEN sqlc.narg (notes)::TEXT
    ELSE notes
  END
WHERE
  id = sqlc.arg (id)
  AND deleted_at IS NULL
RETURNING
  id;

-- name: DeleteStudent :one
-- Soft-deletes a student; schedules and payments keep resolvable soft links
UPDATE students.students
SET
  deleted_at = CURRENT_TIMESTAMP
WHERE
  id = sqlc.arg (id)
  AND deleted_at IS NULL
RETURNING
  id;

-- name: UpdateParent :one
-- Updates a parent's information and returns the updated record. Null leaves
-- a required field as it is
UPDATE students.parents
SET
  first_name = COALESCE(sqlc.narg (first_name), first_name),
  last_name = CASE
    WHEN sqlc.arg (update_last_name)::BOOLEAN THEN sqlc.narg (last_name)::TEXT
    ELSE last_name
  END,
  email = CASE
    WHEN sqlc.arg (update_email)::BOOLEAN THEN sqlc.narg (email)::TEXT
    ELSE email
  END,
  phone_number = CASE
    WHEN sqlc.arg (update_phone_number)::BOOLEAN THEN sqlc.narg (phone_number)::TEXT
    ELSE phone_number
  END
WHERE
  id = sqlc.arg (id)
RETURNING
  *;

-- name: DeleteStudentParent :one
-- Unlinks a parent from a student, removing the parent if no other student references them
-- Returns no rows if the parent isn't linked to the student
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
  parent_id
FROM
  unlinked;
