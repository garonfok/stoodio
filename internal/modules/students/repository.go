package students

import (
	students "api/internal/modules/students/db"
	"api/internal/platform/database"
	"api/internal/platform/list"
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	CreateStudent(ctx context.Context, input CreateStudentInput) (uuid.UUID, error)
	GetStudents(ctx context.Context) ([]Student, error)
	GetStudent(ctx context.Context, id uuid.UUID) (Student, error)
	UpdateStudent(ctx context.Context, id uuid.UUID, input UpdateStudentInput) error
	CreateStudentStatus(ctx context.Context, studentId uuid.UUID, isActive bool) (StudentStatus, error)
	DeleteStudent(ctx context.Context, id uuid.UUID) error

	CreateParent(ctx context.Context, input CreateParentInput) (Parent, error)
	CreateStudentParent(ctx context.Context, studentId uuid.UUID, parentId uuid.UUID) error
	GetParents(ctx context.Context) (map[uuid.UUID][]Parent, error)
	GetParentsByStudentId(ctx context.Context, studentId uuid.UUID) ([]Parent, error)
	SetParentOrder(ctx context.Context, studentId uuid.UUID, parentIds []uuid.UUID) error
	UpdateParent(ctx context.Context, id uuid.UUID, input UpdateParentInput) (Parent, error)
	DeleteStudentParent(ctx context.Context, studentId uuid.UUID, parentId uuid.UUID) error
}

type repository struct {
	querier students.Querier
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{querier: students.New(pool)}
}

func (r *repository) q(ctx context.Context) students.Querier {
	if tx := database.ExtractTx(ctx); tx != nil {
		return students.New(tx)
	}
	return r.querier
}

func (r *repository) CreateStudent(ctx context.Context, input CreateStudentInput) (uuid.UUID, error) {
	id, err := r.q(ctx).CreateStudent(ctx, students.CreateStudentParams(input))
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create student: %w", err)
	}
	return id, nil
}

// GetStudents returns the students without their parents
func (r *repository) GetStudents(ctx context.Context) ([]Student, error) {
	records, err := r.q(ctx).ListStudents(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get students: %w", err)
	}
	return list.Map(records, func(record students.ListStudentsRow) Student {
		return toStudent(students.GetStudentRow(record))
	}), nil
}

// GetStudent returns the student without their parents
func (r *repository) GetStudent(ctx context.Context, id uuid.UUID) (Student, error) {
	record, err := r.q(ctx).GetStudent(ctx, id)
	if err != nil {
		return Student{}, database.MapNotFound(err, ErrStudentNotFound, "failed to get student")
	}
	return toStudent(record), nil
}

func (r *repository) UpdateStudent(ctx context.Context, id uuid.UUID, input UpdateStudentInput) error {
	_, err := r.q(ctx).UpdateStudent(ctx, students.UpdateStudentParams{
		ID:                id,
		FirstName:         input.FirstName.Value,
		UpdateLastName:    input.LastName.IsSet,
		LastName:          input.LastName.Value,
		Instrument:        input.Instrument.Value,
		UpdateEmail:       input.Email.IsSet,
		Email:             input.Email.Value,
		UpdatePhoneNumber: input.PhoneNumber.IsSet,
		PhoneNumber:       input.PhoneNumber.Value,
		UpdateNotes:       input.Notes.IsSet,
		Notes:             input.Notes.Value,
	})
	return database.MapNotFound(err, ErrStudentNotFound, "failed to update student")
}

func (r *repository) CreateStudentStatus(ctx context.Context, studentId uuid.UUID, isActive bool) (StudentStatus, error) {
	record, err := r.q(ctx).CreateStudentStatus(ctx, students.CreateStudentStatusParams{
		StudentID: studentId,
		IsActive:  isActive,
	})
	if err != nil {
		return StudentStatus{}, fmt.Errorf("failed to create student status: %w", err)
	}
	return StudentStatus(record), nil
}

func (r *repository) DeleteStudent(ctx context.Context, id uuid.UUID) error {
	_, err := r.q(ctx).DeleteStudent(ctx, id)
	return database.MapNotFound(err, ErrStudentNotFound, "failed to delete student")
}

func (r *repository) CreateParent(ctx context.Context, input CreateParentInput) (Parent, error) {
	record, err := r.q(ctx).CreateParent(ctx, students.CreateParentParams(input))
	if err != nil {
		return Parent{}, fmt.Errorf("failed to create parent: %w", err)
	}
	return toParent(record), nil
}

func (r *repository) CreateStudentParent(ctx context.Context, studentId uuid.UUID, parentId uuid.UUID) error {
	err := r.q(ctx).CreateStudentParent(ctx, students.CreateStudentParentParams{
		StudentID: studentId,
		ParentID:  parentId,
	})
	if err != nil {
		return fmt.Errorf("failed to create student parent: %w", err)
	}
	return nil
}

// GetParents returns every student's parents by the student's id
func (r *repository) GetParents(ctx context.Context) (map[uuid.UUID][]Parent, error) {
	records, err := r.q(ctx).ListParents(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get parents: %w", err)
	}

	parents := map[uuid.UUID][]Parent{}
	for _, record := range records {
		parents[record.StudentID] = append(parents[record.StudentID], Parent{
			ID:          record.ID,
			FirstName:   record.FirstName,
			LastName:    record.LastName,
			Email:       record.Email,
			PhoneNumber: record.PhoneNumber,
		})
	}
	return parents, nil
}

func (r *repository) GetParentsByStudentId(ctx context.Context, studentId uuid.UUID) ([]Parent, error) {
	records, err := r.q(ctx).ListParentsByStudent(ctx, studentId)
	if err != nil {
		return nil, fmt.Errorf("failed to get student parents: %w", err)
	}
	return list.Map(records, toParent), nil
}

func (r *repository) SetParentOrder(ctx context.Context, studentId uuid.UUID, parentIds []uuid.UUID) error {
	err := r.q(ctx).SetParentOrder(ctx, students.SetParentOrderParams{
		StudentID: studentId,
		ParentIds: parentIds,
	})
	if err != nil {
		return fmt.Errorf("failed to set parent order: %w", err)
	}
	return nil
}

func (r *repository) UpdateParent(ctx context.Context, id uuid.UUID, input UpdateParentInput) (Parent, error) {
	record, err := r.q(ctx).UpdateParent(ctx, students.UpdateParentParams{
		ID:                id,
		FirstName:         input.FirstName.Value,
		UpdateLastName:    input.LastName.IsSet,
		LastName:          input.LastName.Value,
		UpdateEmail:       input.Email.IsSet,
		Email:             input.Email.Value,
		UpdatePhoneNumber: input.PhoneNumber.IsSet,
		PhoneNumber:       input.PhoneNumber.Value,
	})
	if err != nil {
		return Parent{}, database.MapNotFound(err, ErrParentNotFound, "failed to update parent")
	}
	return toParent(record), nil
}

func (r *repository) DeleteStudentParent(ctx context.Context, studentId uuid.UUID, parentId uuid.UUID) error {
	_, err := r.q(ctx).DeleteStudentParent(ctx, students.DeleteStudentParentParams{
		StudentID: studentId,
		ParentID:  parentId,
	})
	return database.MapNotFound(err, ErrParentNotFound, "failed to delete student parent link")
}

func toStudent(record students.GetStudentRow) Student {
	return Student{
		ID:          record.ID,
		FirstName:   record.FirstName,
		LastName:    record.LastName,
		Instrument:  record.Instrument,
		Email:       record.Email,
		PhoneNumber: record.PhoneNumber,
		Notes:       record.Notes,
		IsActive:    record.IsActive,
		CreatedAt:   record.CreatedAt,
	}
}

func toParent(record students.StudentsParent) Parent {
	return Parent(record)
}
