package settings

import "api/internal/platform/optional"

// Settings are the studio's own settings. The defaults only fill in forms, so
// changing them doesn't change any lesson or student
type Settings struct {
	Timezone            string // IANA name; lessons are shown and added in it
	DefaultDurationMins int32
	DefaultRateCents    *int64   // per lesson
	StudioAddress       *Address // suggested for a student's first lesson
}

type Address struct {
	Name               *string
	Line1              string
	Line2              *string
	Locality           string
	AdministrativeArea string // two-letter state code
	PostalCode         *string
}

// UpdateSettingsInput leaves a field as it is if it isn't set
type UpdateSettingsInput struct {
	Timezone            optional.Optional[string]
	DefaultDurationMins optional.Optional[int32]
	DefaultRateCents    optional.Optional[int64]   // null clears it
	StudioAddress       optional.Optional[Address] // null clears it
}

type AddressBody struct {
	Name               *string `json:"name"`
	Line1              string  `json:"line_1"`
	Line2              *string `json:"line_2"`
	Locality           string  `json:"locality"`
	AdministrativeArea string  `json:"administrative_area"`
	PostalCode         *string `json:"postal_code"`
}

type PatchSettingsRequest struct {
	Timezone            optional.Optional[string]      `json:"timezone"`
	DefaultDurationMins optional.Optional[int32]       `json:"default_duration_mins"`
	DefaultRateCents    optional.Optional[int64]       `json:"default_rate_cents"`
	StudioAddress       optional.Optional[AddressBody] `json:"studio_address"`
}

type SettingsResponse struct {
	Timezone            string       `json:"timezone"`
	DefaultDurationMins int32        `json:"default_duration_mins"`
	DefaultRateCents    *int64       `json:"default_rate_cents"`
	StudioAddress       *AddressBody `json:"studio_address"`
}
