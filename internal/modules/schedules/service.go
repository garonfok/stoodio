package students

import (
	repository "api/internal/students/repository"
	"context"
	"fmt"
)

type Service struct {
	repo repository.Querier
}

func NewService(repo repository.Querier) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) GetAllStudents(ctx context.Context) ([]repository.StudentsStudent, error) {
	students, err := s.repo.GetAllStudents(ctx)

	if err != nil {
		return nil, fmt.Errorf("failed to fetch students from database: %w", err)
	}

	return students, nil
}
