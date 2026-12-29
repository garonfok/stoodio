package students

import (
	"api/internal/platform/database"
	"api/internal/platform/list"
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"
)

type Service interface {
	CreateStudent(ctx context.Context, input CreateStudentInput) (Student, error)
	GetStudents(ctx context.Context) ([]Student, error)
	GetStudent(ctx context.Context, id uuid.UUID) (Student, error)
	PatchStudent(ctx context.Context, id uuid.UUID, input UpdateStudentInput) (Student, error)
	SetStudentStatus(ctx context.Context, id uuid.UUID, isActive bool) (StudentStatus, error)
	DeleteStudent(ctx context.Context, id uuid.UUID) error

	AddParent(ctx context.Context, studentId uuid.UUID, input CreateParentInput) (Parent, error)
	PatchParent(ctx context.Context, id uuid.UUID, input UpdateParentInput) (Parent, error)
	DeleteParent(ctx context.Context, studentId uuid.UUID, parentId uuid.UUID) error
	SetParentOrder(ctx context.Context, studentId uuid.UUID, parentIds []uuid.UUID) error

	// Used by other modules
	StudentExists(ctx context.Context, id uuid.UUID) (bool, error)
	ListActiveStudentIDs(ctx context.Context) ([]uuid.UUID, error)
	OnLeave(react func(ctx context.Context, studentId uuid.UUID) error)
}

type service struct {
	repo    Repository
	uow     database.UnitOfWork
	onLeave []func(ctx context.Context, studentId uuid.UUID) error
}

func NewService(repo Repository, uow database.UnitOfWork) Service {
	return &service{repo: repo, uow: uow}
}

// CreateStudent also gives the student their first status: active
func (s *service) CreateStudent(ctx context.Context, input CreateStudentInput) (Student, error) {
	return database.InTx(ctx, s.uow, func(ctx context.Context) (Student, error) {
		id, err := s.repo.CreateStudent(ctx, input)
		if err != nil {
			return Student{}, err
		}
		if _, err := s.repo.CreateStudentStatus(ctx, id, true); err != nil {
			return Student{}, err
		}
		return s.GetStudent(ctx, id)
	})
}

func (s *service) GetStudents(ctx context.Context) ([]Student, error) {
	students, err := s.repo.GetStudents(ctx)
	if err != nil {
		return nil, err
	}
	parents, err := s.repo.GetParents(ctx)
	if err != nil {
		return nil, err
	}
	for i := range students {
		students[i].Parents = append([]Parent{}, parents[students[i].ID]...) // never nil
	}
	return students, nil
}

func (s *service) GetStudent(ctx context.Context, id uuid.UUID) (Student, error) {
	student, err := s.repo.GetStudent(ctx, id)
	if err != nil {
		return Student{}, err
	}
	student.Parents, err = s.repo.GetParentsByStudentId(ctx, id)
	return student, err
}

func (s *service) PatchStudent(ctx context.Context, id uuid.UUID, input UpdateStudentInput) (Student, error) {
	if err := s.repo.UpdateStudent(ctx, id, input); err != nil {
		return Student{}, err
	}
	return s.GetStudent(ctx, id)
}

// SetStudentStatus counts marking a student inactive as leaving. See OnLeave
func (s *service) SetStudentStatus(ctx context.Context, id uuid.UUID, isActive bool) (StudentStatus, error) {
	return database.InTx(ctx, s.uow, func(ctx context.Context) (StudentStatus, error) {
		if _, err := s.repo.GetStudent(ctx, id); err != nil {
			return StudentStatus{}, err
		}
		status, err := s.repo.CreateStudentStatus(ctx, id, isActive)
		if err != nil || isActive {
			return status, err
		}
		return status, s.leave(ctx, id)
	})
}

// DeleteStudent counts as the student leaving. See OnLeave
func (s *service) DeleteStudent(ctx context.Context, id uuid.UUID) error {
	return s.uow.Do(ctx, func(ctx context.Context) error {
		if err := s.repo.DeleteStudent(ctx, id); err != nil {
			return err
		}
		return s.leave(ctx, id)
	})
}

// AddParent puts the new parent after the student's other parents
func (s *service) AddParent(ctx context.Context, studentId uuid.UUID, input CreateParentInput) (Parent, error) {
	return database.InTx(ctx, s.uow, func(ctx context.Context) (Parent, error) {
		if _, err := s.repo.GetStudent(ctx, studentId); err != nil {
			return Parent{}, err
		}
		parent, err := s.repo.CreateParent(ctx, input)
		if err != nil {
			return Parent{}, err
		}

		parents, err := s.repo.GetParentsByStudentId(ctx, studentId)
		if err != nil {
			return Parent{}, err
		}
		if err := s.repo.CreateStudentParent(ctx, studentId, parent.ID); err != nil {
			return Parent{}, err
		}
		return parent, s.repo.SetParentOrder(ctx, studentId, append(parentIDs(parents), parent.ID))
	})
}

func (s *service) PatchParent(ctx context.Context, id uuid.UUID, input UpdateParentInput) (Parent, error) {
	return s.repo.UpdateParent(ctx, id, input)
}

func (s *service) DeleteParent(ctx context.Context, studentId uuid.UUID, parentId uuid.UUID) error {
	return s.repo.DeleteStudentParent(ctx, studentId, parentId)
}

// SetParentOrder changes the order of a student's parents. It needs all of them,
// so that every parent has a place
func (s *service) SetParentOrder(ctx context.Context, studentId uuid.UUID, parentIds []uuid.UUID) error {
	return s.uow.Do(ctx, func(ctx context.Context) error {
		student, err := s.GetStudent(ctx, studentId)
		if err != nil {
			return err
		}
		isMissing := func(id uuid.UUID) bool { return !slices.Contains(parentIds, id) }
		if len(parentIds) != len(student.Parents) || slices.ContainsFunc(parentIDs(student.Parents), isMissing) {
			return ErrParentMismatch
		}
		return s.repo.SetParentOrder(ctx, studentId, parentIds)
	})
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
			ids = append(ids, student.ID)
		}
	}
	return ids, nil
}

// OnLeave lets another module react when a student leaves, without this module
// knowing about it. It runs in the same unit of work, so if react fails, the
// student doesn't leave either. Call it at startup
func (s *service) OnLeave(react func(ctx context.Context, studentId uuid.UUID) error) {
	s.onLeave = append(s.onLeave, react)
}

func (s *service) leave(ctx context.Context, studentId uuid.UUID) error {
	for _, react := range s.onLeave {
		if err := react(ctx, studentId); err != nil {
			return err
		}
	}
	return nil
}

func parentIDs(parents []Parent) []uuid.UUID {
	return list.Map(parents, func(parent Parent) uuid.UUID { return parent.ID })
}
