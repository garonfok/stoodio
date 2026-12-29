-- +goose Up
ALTER TABLE students.students
ADD COLUMN phone_number TEXT, -- ITU E.164 format, like a parent's
ADD COLUMN notes TEXT;

-- The first parent is the primary contact. Ties are sorted by parent_id, which
-- is the order the parents were added in
ALTER TABLE students.students_parents
ADD COLUMN sort_order INT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE students.students_parents
DROP COLUMN sort_order;

ALTER TABLE students.students
DROP COLUMN phone_number,
DROP COLUMN notes;
