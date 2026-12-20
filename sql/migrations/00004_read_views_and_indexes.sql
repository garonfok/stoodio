-- +goose Up
-- A lesson with its online link and address, if it has them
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

-- The latest status row for each student that has one. Students with no
-- status history have no row here; what that means is up to the service
CREATE VIEW students.current_status AS
SELECT DISTINCT ON (student_id)
  student_id,
  is_active,
  created_at AS changed_at
FROM
  students.student_status_history
ORDER BY
  student_id,
  created_at DESC,
  id DESC;

-- For GetUpcomingLesson and ListLessonsBetween
CREATE INDEX idx_lesson_occurrences_scheduled_date ON schedules.lesson_occurrences (scheduled_date);

-- For students.current_status; matches its DISTINCT ON order
CREATE INDEX idx_student_status_history_latest ON students.student_status_history (student_id, created_at DESC, id DESC);

-- +goose Down
DROP INDEX students.idx_student_status_history_latest;

DROP INDEX schedules.idx_lesson_occurrences_scheduled_date;

DROP VIEW students.current_status;

DROP VIEW schedules.lesson_details;
