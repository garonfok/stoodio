package students

import (
	"api/internal/platform/database"
	"context"
	"fmt"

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

func (s *service) CreateStudent(ctx context.Context, input CreateStudentInput) (Student, error) {
	var student Student
	err := s.uow.Do(ctx, func(ctx context.Context) error {
		var err error
		student, err = s.repo.CreateStudent(ctx, input)
		if err != nil {
			return err
		}
		createStudentStatusInput := CreateStudentStatusInput{
			StudentID: student.Id,
			IsActive:  true,
		}

		status, err := s.repo.CreateStudentStatus(ctx, createStudentStatusInput)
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
	var studentStatus StudentStatus
	err := s.uow.Do(ctx, func(ctx context.Context) error {
		var err error
		_, err = s.repo.GetStudent(ctx, input.StudentID)
		if err != nil {
			return err
		}

		studentStatus, err = s.repo.CreateStudentStatus(ctx, input)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return StudentStatus{}, err
	}
	return studentStatus, nil
}

func (s *service) AddParent(ctx context.Context, input CreateParentInput) (Parent, error) {
	var parent Parent
	err := s.uow.Do(ctx, func(ctx context.Context) error {
		var err error
		_, err = s.repo.GetStudent(ctx, input.StudentId)
		if err != nil {
			return err
		}
		parent, err = s.repo.CreateParent(ctx, input)
		if err != nil {
			return err
		}
		err = s.repo.CreateStudentParent(ctx, input.StudentId, parent.Id)
		if err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return Parent{}, err
	}

	return parent, nil
}

func (s *service) GetStudents(ctx context.Context) ([]Student, error) {
	students, err := s.repo.GetStudents(ctx)

	if err != nil {
		return nil, fmt.Errorf("failed to fetch students from database: %w", err)
	}

	return students, nil
}

func (s *service) GetStudent(ctx context.Context, id uuid.UUID) (Student, error) {
	var student Student
	err := s.uow.Do(ctx, func(ctx context.Context) error {
		var err error
		student, err = s.repo.GetStudent(ctx, id)
		if err != nil {
			return err
		}
		parents, err := s.repo.GetParentsByStudentId(ctx, student.Id)
		if err != nil {
			return err
		}

		student.Parents = parents

		return nil
	})

	if err != nil {
		return Student{}, err
	}
	return student, nil
}

func (s *service) PatchStudent(ctx context.Context, input UpdateStudentInput) (Student, error) {
	var err error
	student, err := s.repo.UpdateStudent(ctx, input)
	if err != nil {
		return Student{}, err
	}

	return student, nil
}

func (s *service) PatchParent(ctx context.Context, input UpdateParentInput) (Parent, error) {
	var err error
	parent, err := s.repo.UpdateParent(ctx, input)
	if err != nil {
		return Parent{}, err
	}

	return parent, nil
}
func (s *service) DeleteStudent(ctx context.Context, id uuid.UUID) (DeletedStudent, error) {
	deletedStudent, err := s.repo.DeleteStudent(ctx, id)
	if err != nil {
		return DeletedStudent{}, err
	}
	return deletedStudent, nil
}

func (s *service) DeleteParent(ctx context.Context, input DeleteParentInput) error {
	return s.repo.DeleteStudentParent(ctx, input)
}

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
