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
		return []Student{}, fmt.Errorf("failed to get students: %w", err)
	}

	var s []Student

	for _, record := range records {
		student := Student{
			Id:         record.ID,
			FirstName:  record.FirstName,
			LastName:   record.LastName,
			Instrument: record.Instrument,
			Email:      record.Email,
		}
		s = append(s, student)
	}

	return s, nil
}

func (r *repository) RestoreStudent(ctx context.Context, id uuid.UUID) (Student, error) {
	record, err := r.q(ctx).RestoreStudent(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Student{}, ErrStudentNotFound
		}
		return Student{}, fmt.Errorf("failed to restore student: %w", err)
	}
	student := Student{
		Id:         record.ID,
		FirstName:  record.FirstName,
		LastName:   record.LastName,
		Instrument: record.Instrument,
		Email:      record.Email,
		CreatedAt:  record.CreatedAt,
	}
	return student, nil
}

func (r *repository) CreateStudent(ctx context.Context, input CreateStudentInput) (Student, error) {
	params := students.CreateStudentParams{
		FirstName:  input.FirstName,
		LastName:   input.LastName,
		Instrument: input.Instrument,
		Email:      input.Email,
	}

	record, err := r.q(ctx).CreateStudent(ctx, params)
	if err != nil {
		return Student{}, fmt.Errorf("failed to create student: %w", err)
	}

	student := Student{
		Id:         record.ID,
		FirstName:  record.FirstName,
		LastName:   record.LastName,
		Instrument: record.Instrument,
		Email:      record.Email,
		CreatedAt:  record.CreatedAt,
	}

	return student, nil
}

func (r *repository) CreateParent(ctx context.Context, input CreateParentInput) (Parent, error) {
	params := students.CreateParentParams{
		FirstName:   input.FirstName,
		LastName:    input.LastName,
		Email:       input.Email,
		PhoneNumber: input.PhoneNumber,
	}

	record, err := r.q(ctx).CreateParent(ctx, params)
	if err != nil {
		return Parent{}, fmt.Errorf("failed to create parent: %w", err)
	}

	parent := Parent{
		Id:          record.ID,
		FirstName:   record.FirstName,
		LastName:    record.LastName,
		Email:       record.Email,
		PhoneNumber: record.PhoneNumber,
	}

	return parent, nil
}

func (r *repository) CreateStudentParent(ctx context.Context, studentId uuid.UUID, parentId uuid.UUID) error {
	params := students.CreateStudentParentParams{StudentID: studentId, ParentID: parentId}

	err := r.q(ctx).CreateStudentParent(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to create student parent: %w", err)
	}

	return nil
}

func (r *repository) CreateStudentStatus(ctx context.Context, input CreateStudentStatusInput) (StudentStatus, error) {
	params := students.CreateStudentStatusParams{
		StudentID: input.StudentID,
		IsActive:  input.IsActive,
	}

	record, err := r.q(ctx).CreateStudentStatus(ctx, params)
	if err != nil {
		return StudentStatus{}, fmt.Errorf("failed to create student status: %w", err)
	}

	studentStatus := StudentStatus{
		ID:        record.ID,
		StudentID: record.StudentID,
		IsActive:  record.IsActive,
		CreatedAt: record.CreatedAt,
	}

	return studentStatus, nil
}

func (r *repository) GetStudents(ctx context.Context) ([]Student, error) {
	records, err := r.q(ctx).ListStudents(ctx)
	if err != nil {
		return []Student{}, fmt.Errorf("failed to get students: %w", err)
	}

	var s []Student

	for _, record := range records {
		student := Student{
			Id:         record.ID,
			FirstName:  record.FirstName,
			LastName:   record.LastName,
			Instrument: record.Instrument,
			Email:      record.Email,
			IsActive:   record.IsActive,
		}
		s = append(s, student)
	}

	return s, nil
}

func (r *repository) GetStudent(ctx context.Context, id uuid.UUID) (Student, error) {
	record, err := r.q(ctx).GetStudent(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Student{}, ErrStudentNotFound
		}
		return Student{}, fmt.Errorf("failed to get student: %w", err)
	}

	student := Student{
		Id:         record.ID,
		FirstName:  record.FirstName,
		LastName:   record.LastName,
		Instrument: record.Instrument,
		Email:      record.Email,
		CreatedAt:  record.CreatedAt,
		IsActive:   record.IsActive,
	}

	return student, nil
}

func (r *repository) GetStudentStatus(ctx context.Context, id uuid.UUID) (StudentStatus, error) {
	record, err := r.q(ctx).GetStudentStatus(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StudentStatus{}, ErrStudentNotFound
		}
		return StudentStatus{}, fmt.Errorf("failed to get student status: %w", err)
	}
	studentStatus := StudentStatus{
		ID:        record.ID,
		IsActive:  record.IsActive,
		CreatedAt: record.CreatedAt,
		StudentID: record.StudentID,
	}
	return studentStatus, nil
}

func (r *repository) GetParentsByStudentId(ctx context.Context, studentId uuid.UUID) ([]Parent, error) {
	record, err := r.q(ctx).ListParentsByStudent(ctx, studentId)
	if err != nil {
		return []Parent{}, fmt.Errorf("failed to get student parents: %w", err)
	}

	parents := make([]Parent, 0, len(record))
	for _, record := range record {
		parents = append(parents, Parent{
			Id:          record.ID,
			FirstName:   record.FirstName,
			LastName:    record.LastName,
			Email:       record.Email,
			PhoneNumber: record.PhoneNumber,
		})
	}

	return parents, nil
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

	studentRecord, err := r.q(ctx).UpdateStudent(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Student{}, ErrStudentNotFound
		}
		return Student{}, fmt.Errorf("failed to patch student: %w", err)
	}
	student := Student{
		Id:         studentRecord.ID,
		FirstName:  studentRecord.FirstName,
		LastName:   studentRecord.LastName,
		Instrument: studentRecord.Instrument,
		Email:      studentRecord.Email,
		CreatedAt:  studentRecord.CreatedAt,
	}
	return student, nil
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

	parentRecord, err := r.q(ctx).UpdateParent(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Parent{}, ErrParentNotFound
		}
		return Parent{}, fmt.Errorf("failed to patch parent: %w", err)
	}
	student := Parent{
		Id:          parentRecord.ID,
		FirstName:   parentRecord.FirstName,
		LastName:    parentRecord.LastName,
		Email:       parentRecord.Email,
		PhoneNumber: parentRecord.PhoneNumber,
	}
	return student, nil
}

func (r *repository) DeleteStudent(ctx context.Context, id uuid.UUID) (DeletedStudent, error) {
	record, err := r.q(ctx).DeleteStudent(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DeletedStudent{}, ErrStudentNotFound
		}
		return DeletedStudent{}, fmt.Errorf("failed to delete student: %w", err)
	}
	deletedStudent := DeletedStudent{
		Id:        record.ID,
		DeletedAt: *record.DeletedAt,
	}
	return deletedStudent, nil
}

func (r *repository) DeleteStudentParent(ctx context.Context, input DeleteParentInput) error {
	params := students.DeleteStudentParentParams{
		StudentID: input.StudentId,
		ParentID:  input.ParentId,
	}

	rows, err := r.q(ctx).DeleteStudentParent(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to delete student parent link: %w", err)
	}
	if rows == 0 {
		return ErrParentNotFound
	}
	return nil
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{
		db:      pool,
		querier: students.New(pool),
	}
}
