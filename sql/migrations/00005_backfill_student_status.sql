-- +goose Up
-- Gives every student without status history the status they are treated as
-- today (active), so queries no longer need a default
INSERT INTO
  students.student_status_history (student_id, is_active)
SELECT
  s.id,
  TRUE
FROM
  students.students s
WHERE
  NOT EXISTS (
    SELECT
      1
    FROM
      students.student_status_history h
    WHERE
      h.student_id = s.id
  );

-- +goose Down
-- Nothing to undo: backfilled rows can't be told apart from real ones
