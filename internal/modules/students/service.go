package students

import (
	"api/internal/platform/database"
	"context"
	"errors"

	"github.com/google/uuid"
)

type Service interface {
	CreateStudent(ctx context.Context, input CreateStudentInput) (Student, error)
	SetStudentStatus(ctx context.Context, input CreateStudentStatusInput) (StudentStatus, error)
	AddParent(ctx context.Context, input CreateParentInput) (Parent, error)
	GetStudents(ctx context.Context) ([]Student, error)
	GetStudent(ctx context.Context, id uuid.UUID) (Student, error)
	PatchStudent(ctx context.Context, input UpdateStudentInput) (Student, error)
	PatchParent(ctx context.Context, input UpdateParentInput) (Parent, error)
	DeleteStudent(ctx context.Context, id uuid.UUID) (DeletedStudent, error)
	DeleteParent(ctx context.Context, input DeleteParentInput) error

	// Used by other modules
	StudentExists(ctx context.Context, id uuid.UUID) (bool, error)
	ListActiveStudentIDs(ctx context.Context) ([]uuid.UUID, error)
}

type service struct {
	repo Repository
	uow  database.UnitOfWork
}

func NewService(repo Repository, uow database.UnitOfWork) Service {
	return &service{
		repo: repo,
		uow:  uow,
	}
}

// CreateStudent also gives the student their first status: active
func (s *service) CreateStudent(ctx context.Context, input CreateStudentInput) (Student, error) {
	var student Student
	err := s.uow.Do(ctx, func(ctx context.Context) error {
		var err error
		student, err = s.repo.CreateStudent(ctx, input)
		if err != nil {
			return err
		}

		status, err := s.repo.CreateStudentStatus(ctx, CreateStudentStatusInput{StudentID: student.Id, IsActive: true})
		if err != nil {
			return err
		}
		student.IsActive = status.IsActive
		return nil
	})
	if err != nil {
		return Student{}, err
	}
	return student, nil
}

func (s *service) SetStudentStatus(ctx context.Context, input CreateStudentStatusInput) (StudentStatus, error) {
	var status StudentStatus
	err := s.uow.Do(ctx, func(ctx context.Context) error {
		if _, err := s.repo.GetStudent(ctx, input.StudentID); err != nil {
			return err
		}

		var err error
		status, err = s.repo.CreateStudentStatus(ctx, input)
		return err
	})
	if err != nil {
		return StudentStatus{}, err
	}
	return status, nil
}

func (s *service) AddParent(ctx context.Context, input CreateParentInput) (Parent, error) {
	var parent Parent
	err := s.uow.Do(ctx, func(ctx context.Context) error {
		if _, err := s.repo.GetStudent(ctx, input.StudentId); err != nil {
			return err
		}

		var err error
		parent, err = s.repo.CreateParent(ctx, input)
		if err != nil {
			return err
		}
		return s.repo.CreateStudentParent(ctx, input.StudentId, parent.Id)
	})
	if err != nil {
		return Parent{}, err
	}
	return parent, nil
}

func (s *service) GetStudents(ctx context.Context) ([]Student, error) {
	return s.repo.GetStudents(ctx)
}

func (s *service) GetStudent(ctx context.Context, id uuid.UUID) (Student, error) {
	student, err := s.repo.GetStudent(ctx, id)
	if err != nil {
		return Student{}, err
	}

	student.Parents, err = s.repo.GetParentsByStudentId(ctx, id)
	if err != nil {
		return Student{}, err
	}
	return student, nil
}

func (s *service) PatchStudent(ctx context.Context, input UpdateStudentInput) (Student, error) {
	return s.repo.UpdateStudent(ctx, input)
}

func (s *service) PatchParent(ctx context.Context, input UpdateParentInput) (Parent, error) {
	return s.repo.UpdateParent(ctx, input)
}

func (s *service) DeleteStudent(ctx context.Context, id uuid.UUID) (DeletedStudent, error) {
	return s.repo.DeleteStudent(ctx, id)
}

func (s *service) DeleteParent(ctx context.Context, input DeleteParentInput) error {
	return s.repo.DeleteStudentParent(ctx, input)
}

// StudentExists reports whether a student exists and isn't deleted
func (s *service) StudentExists(ctx context.Context, id uuid.UUID) (bool, error) {
	_, err := s.repo.GetStudent(ctx, id)
	if errors.Is(err, ErrStudentNotFound) {
		return false, nil
	}
	return err == nil, err
}

// ListActiveStudentIDs returns the ids of students who are active and not deleted
func (s *service) ListActiveStudentIDs(ctx context.Context) ([]uuid.UUID, error) {
	students, err := s.repo.GetStudents(ctx)
	if err != nil {
		return nil, err
	}

	ids := []uuid.UUID{}
	for _, student := range students {
		if student.IsActive {
			ids = append(ids, student.Id)
		}
	}
	return ids, nil
}
