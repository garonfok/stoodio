package settings

import (
	"api/internal/platform/database"
	"context"
	"errors"
)

// initial is used until something is changed
var initial = Settings{
	Timezone:            "America/Los_Angeles",
	DefaultDurationMins: 60,
}

type Service interface {
	GetSettings(ctx context.Context) (Settings, error)
	UpdateSettings(ctx context.Context, input UpdateSettingsInput) (Settings, error)
}

type service struct {
	repo Repository
	uow  database.UnitOfWork
}

func NewService(repo Repository, uow database.UnitOfWork) Service {
	return &service{repo: repo, uow: uow}
}

func (s *service) GetSettings(ctx context.Context) (Settings, error) {
	settings, err := s.repo.GetSettings(ctx)
	if errors.Is(err, errNeverSaved) {
		return initial, nil
	}
	return settings, err
}

func (s *service) UpdateSettings(ctx context.Context, input UpdateSettingsInput) (Settings, error) {
	return database.InTx(ctx, s.uow, func(ctx context.Context) (Settings, error) {
		settings, err := s.GetSettings(ctx)
		if err != nil {
			return Settings{}, err
		}
		settings = apply(settings, input)
		return settings, s.repo.SaveSettings(ctx, settings)
	})
}

func apply(settings Settings, input UpdateSettingsInput) Settings {
	if input.Timezone.Value != nil {
		settings.Timezone = *input.Timezone.Value
	}
	if input.DefaultDurationMins.Value != nil {
		settings.DefaultDurationMins = *input.DefaultDurationMins.Value
	}
	if input.DefaultRateCents.IsSet {
		settings.DefaultRateCents = input.DefaultRateCents.Value
	}
	if input.StudioAddress.IsSet {
		settings.StudioAddress = input.StudioAddress.Value
	}
	return settings
}
