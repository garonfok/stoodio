package students

import (
	students "api/internal/modules/students/db"
	"api/internal/platform/database"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	CreateStudent(ctx context.Context, input CreateStudentInput) (Student, error)
	CreateStudentStatus(ctx context.Context, input CreateStudentStatusInput) (StudentStatus, error)
	CreateParent(ctx context.Context, input CreateParentInput) (Parent, error)
	CreateStudentParent(ctx context.Context, studentId uuid.UUID, parentId uuid.UUID) error
	GetStudent(ctx context.Context, id uuid.UUID) (Student, error)
	GetStudentStatus(ctx context.Context, id uuid.UUID) (StudentStatus, error)
	GetStudents(ctx context.Context) ([]Student, error)
	GetDeletedStudents(ctx context.Context) ([]Student, error)
	GetParentsByStudentId(ctx context.Context, studentId uuid.UUID) ([]Parent, error)
	UpdateStudent(ctx context.Context, input UpdateStudentInput) (Student, error)
	DeleteStudent(ctx context.Context, id uuid.UUID) (DeletedStudent, error)
	RestoreStudent(ctx context.Context, id uuid.UUID) (Student, error)
	UpdateParent(ctx context.Context, input UpdateParentInput) (Parent, error)
	DeleteStudentParent(ctx context.Context, input DeleteParentInput) error
}

type repository struct {
	db      *pgxpool.Pool
	querier students.Querier
}

func (r *repository) q(ctx context.Context) students.Querier {
	if tx := database.ExtractTx(ctx); tx != nil {
		return students.New(tx)
	}
	return r.querier
}

func (r *repository) GetDeletedStudents(ctx context.Context) ([]Student, error) {
	records, err := r.q(ctx).ListDeletedStudents(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get deleted students: %w", err)
	}

	result := make([]Student, 0, len(records))
	for _, record := range records {
		result = append(result, Student{
			Id:         record.ID,
			FirstName:  record.FirstName,
			LastName:   record.LastName,
			Instrument: record.Instrument,
			Email:      record.Email,
			CreatedAt:  record.CreatedAt,
		})
	}
	return result, nil
}

func (r *repository) RestoreStudent(ctx context.Context, id uuid.UUID) (Student, error) {
	record, err := r.q(ctx).RestoreStudent(ctx, id)
	if err != nil {
		return Student{}, mapNotFound(err, ErrStudentNotFound, "failed to restore student")
	}
	return toStudent(students.CreateStudentRow(record)), nil
}

func (r *repository) CreateStudent(ctx context.Context, input CreateStudentInput) (Student, error) {
	record, err := r.q(ctx).CreateStudent(ctx, students.CreateStudentParams{
		FirstName:  input.FirstName,
		LastName:   input.LastName,
		Instrument: input.Instrument,
		Email:      input.Email,
	})
	if err != nil {
		return Student{}, fmt.Errorf("failed to create student: %w", err)
	}
	return toStudent(record), nil
}

func (r *repository) CreateParent(ctx context.Context, input CreateParentInput) (Parent, error) {
	record, err := r.q(ctx).CreateParent(ctx, students.CreateParentParams{
		FirstName:   input.FirstName,
		LastName:    input.LastName,
		Email:       input.Email,
		PhoneNumber: input.PhoneNumber,
	})
	if err != nil {
		return Parent{}, fmt.Errorf("failed to create parent: %w", err)
	}
	return toParent(record), nil
}

func (r *repository) CreateStudentParent(ctx context.Context, studentId uuid.UUID, parentId uuid.UUID) error {
	params := students.CreateStudentParentParams{StudentID: studentId, ParentID: parentId}
	if err := r.q(ctx).CreateStudentParent(ctx, params); err != nil {
		return fmt.Errorf("failed to create student parent: %w", err)
	}
	return nil
}

func (r *repository) CreateStudentStatus(ctx context.Context, input CreateStudentStatusInput) (StudentStatus, error) {
	record, err := r.q(ctx).CreateStudentStatus(ctx, students.CreateStudentStatusParams{
		StudentID: input.StudentID,
		IsActive:  input.IsActive,
	})
	if err != nil {
		return StudentStatus{}, fmt.Errorf("failed to create student status: %w", err)
	}
	return toStudentStatus(record), nil
}

func (r *repository) GetStudents(ctx context.Context) ([]Student, error) {
	records, err := r.q(ctx).ListStudents(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get students: %w", err)
	}

	result := make([]Student, 0, len(records))
	for _, record := range records {
		result = append(result, toStudentWithStatus(students.GetStudentRow(record)))
	}
	return result, nil
}

func (r *repository) GetStudent(ctx context.Context, id uuid.UUID) (Student, error) {
	record, err := r.q(ctx).GetStudent(ctx, id)
	if err != nil {
		return Student{}, mapNotFound(err, ErrStudentNotFound, "failed to get student")
	}
	return toStudentWithStatus(record), nil
}

func (r *repository) GetStudentStatus(ctx context.Context, id uuid.UUID) (StudentStatus, error) {
	record, err := r.q(ctx).GetStudentStatus(ctx, id)
	if err != nil {
		return StudentStatus{}, mapNotFound(err, ErrStudentNotFound, "failed to get student status")
	}
	return toStudentStatus(record), nil
}

func (r *repository) GetParentsByStudentId(ctx context.Context, studentId uuid.UUID) ([]Parent, error) {
	records, err := r.q(ctx).ListParentsByStudent(ctx, studentId)
	if err != nil {
		return nil, fmt.Errorf("failed to get student parents: %w", err)
	}

	result := make([]Parent, 0, len(records))
	for _, record := range records {
		result = append(result, toParent(record))
	}
	return result, nil
}

func (r *repository) UpdateStudent(ctx context.Context, input UpdateStudentInput) (Student, error) {
	params := students.UpdateStudentParams{
		ID:               input.Id,
		UpdateFirstName:  input.FirstName.IsPresent(),
		FirstName:        input.FirstName.ValueOr(""),
		UpdateLastName:   input.LastName.IsSet,
		LastName:         input.LastName.Value,
		UpdateInstrument: input.Instrument.IsPresent(),
		Instrument:       input.Instrument.ValueOr(""),
		UpdateEmail:      input.Email.IsSet,
		Email:            input.Email.Value,
	}

	record, err := r.q(ctx).UpdateStudent(ctx, params)
	if err != nil {
		return Student{}, mapNotFound(err, ErrStudentNotFound, "failed to update student")
	}
	return toStudent(students.CreateStudentRow(record)), nil
}

func (r *repository) UpdateParent(ctx context.Context, input UpdateParentInput) (Parent, error) {
	params := students.UpdateParentParams{
		ID:                input.Id,
		UpdateFirstName:   input.FirstName.IsPresent(),
		FirstName:         input.FirstName.ValueOr(""),
		UpdateLastName:    input.LastName.IsSet,
		LastName:          input.LastName.Value,
		UpdateEmail:       input.Email.IsSet,
		Email:             input.Email.Value,
		UpdatePhoneNumber: input.PhoneNumber.IsSet,
		PhoneNumber:       input.PhoneNumber.Value,
	}

	record, err := r.q(ctx).UpdateParent(ctx, params)
	if err != nil {
		return Parent{}, mapNotFound(err, ErrParentNotFound, "failed to update parent")
	}
	return toParent(record), nil
}

func (r *repository) DeleteStudent(ctx context.Context, id uuid.UUID) (DeletedStudent, error) {
	record, err := r.q(ctx).DeleteStudent(ctx, id)
	if err != nil {
		return DeletedStudent{}, mapNotFound(err, ErrStudentNotFound, "failed to delete student")
	}
	return DeletedStudent{Id: record.ID, DeletedAt: *record.DeletedAt}, nil
}

func (r *repository) DeleteStudentParent(ctx context.Context, input DeleteParentInput) error {
	rows, err := r.q(ctx).DeleteStudentParent(ctx, students.DeleteStudentParentParams{
		StudentID: input.StudentId,
		ParentID:  input.ParentId,
	})
	if err != nil {
		return fmt.Errorf("failed to delete student parent link: %w", err)
	}
	if rows == 0 {
		return ErrParentNotFound
	}
	return nil
}

// toStudent maps rows without a status. The generated create, update and
// restore rows have the same fields, so they convert to CreateStudentRow
func toStudent(record students.CreateStudentRow) Student {
	return Student{
		Id:         record.ID,
		FirstName:  record.FirstName,
		LastName:   record.LastName,
		Instrument: record.Instrument,
		Email:      record.Email,
		CreatedAt:  record.CreatedAt,
	}
}

func toStudentWithStatus(record students.GetStudentRow) Student {
	return Student{
		Id:         record.ID,
		FirstName:  record.FirstName,
		LastName:   record.LastName,
		Instrument: record.Instrument,
		Email:      record.Email,
		CreatedAt:  record.CreatedAt,
		IsActive:   record.IsActive,
	}
}

func toStudentStatus(record students.StudentsStudentStatusHistory) StudentStatus {
	return StudentStatus{
		ID:        record.ID,
		StudentID: record.StudentID,
		IsActive:  record.IsActive,
		CreatedAt: record.CreatedAt,
	}
}

func toParent(record students.StudentsParent) Parent {
	return Parent{
		Id:          record.ID,
		FirstName:   record.FirstName,
		LastName:    record.LastName,
		Email:       record.Email,
		PhoneNumber: record.PhoneNumber,
	}
}

// mapNotFound returns notFound if the query found no row, and otherwise wraps
// err with msg
func mapNotFound(err error, notFound error, msg string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound
	}
	return fmt.Errorf("%s: %w", msg, err)
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{
		db:      pool,
		querier: students.New(pool),
	}
}
