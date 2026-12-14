package payments

import (
	"api/internal/platform/database"
)

type Service interface {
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
