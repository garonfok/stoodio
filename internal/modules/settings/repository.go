package settings

import (
	settings "api/internal/modules/settings/db"
	"api/internal/platform/database"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	GetSettings(ctx context.Context) (Settings, error)
	SaveSettings(ctx context.Context, input Settings) error
}

type repository struct {
	querier settings.Querier
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{querier: settings.New(pool)}
}

func (r *repository) q(ctx context.Context) settings.Querier {
	if tx := database.ExtractTx(ctx); tx != nil {
		return settings.New(tx)
	}
	return r.querier
}

// GetSettings returns errNeverSaved if there aren't any yet
func (r *repository) GetSettings(ctx context.Context) (Settings, error) {
	record, err := r.q(ctx).GetStudio(ctx)
	if err != nil {
		return Settings{}, database.MapNotFound(err, errNeverSaved, "failed to get settings")
	}
	return Settings{
		Timezone:            record.Timezone,
		DefaultDurationMins: record.DefaultDurationMins,
		DefaultRateCents:    record.DefaultRateCents,
		StudioAddress:       toAddress(record),
	}, nil
}

func (r *repository) SaveSettings(ctx context.Context, input Settings) error {
	params := settings.SaveStudioParams{
		Timezone:            input.Timezone,
		DefaultDurationMins: input.DefaultDurationMins,
		DefaultRateCents:    input.DefaultRateCents,
	}
	if address := input.StudioAddress; address != nil {
		params.AddressName = address.Name
		params.AddressLine1 = &address.Line1
		params.AddressLine2 = address.Line2
		params.Locality = &address.Locality
		params.AdministrativeArea = &address.AdministrativeArea
		params.PostalCode = address.PostalCode
	}
	if err := r.q(ctx).SaveStudio(ctx, params); err != nil {
		return fmt.Errorf("failed to save settings: %w", err)
	}
	return nil
}

func toAddress(record settings.GetStudioRow) *Address {
	if record.AddressLine1 == nil {
		return nil
	}
	return &Address{
		Name:               record.AddressName,
		Line1:              *record.AddressLine1,
		Line2:              record.AddressLine2,
		Locality:           *record.Locality,
		AdministrativeArea: *record.AdministrativeArea,
		PostalCode:         record.PostalCode,
	}
}
