package settings

import (
	"api/internal/platform/httpx"
	"api/internal/platform/optional"
	"log/slog"
	"net/http"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /settings", h.handleGetSettings)
	mux.HandleFunc("PATCH /settings", h.handlePatchSettings)
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error, msg string) {
	slog.ErrorContext(r.Context(), msg, "error", err)
	http.Error(w, msg, http.StatusInternalServerError)
}

func (h *Handler) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.service.GetSettings(r.Context())
	if err != nil {
		h.writeError(w, r, err, "Failed to get settings")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, toSettingsResponse(settings))
}

func (h *Handler) handlePatchSettings(w http.ResponseWriter, r *http.Request) {
	body, ok := httpx.ReadBody[PatchSettingsRequest](w, r)
	if !ok {
		return
	}

	settings, err := h.service.UpdateSettings(r.Context(), UpdateSettingsInput{
		Timezone:            body.Timezone,
		DefaultDurationMins: body.DefaultDurationMins,
		DefaultRateCents:    body.DefaultRateCents,
		StudioAddress: optional.Optional[Address]{
			Value: (*Address)(body.StudioAddress.Value),
			IsSet: body.StudioAddress.IsSet,
		},
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to update settings")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, toSettingsResponse(settings))
}

func toSettingsResponse(settings Settings) SettingsResponse {
	return SettingsResponse{
		Timezone:            settings.Timezone,
		DefaultDurationMins: settings.DefaultDurationMins,
		DefaultRateCents:    settings.DefaultRateCents,
		StudioAddress:       (*AddressBody)(settings.StudioAddress),
	}
}
