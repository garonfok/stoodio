package students

import "errors"

var (
	ErrStudentNotFound = errors.New("student not found")
	ErrParentNotFound  = errors.New("parent not found")
	ErrParentMismatch  = errors.New("parent_ids must have each of the student's parents once")
)
