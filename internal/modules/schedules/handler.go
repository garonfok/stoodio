package schedules

import (
	"net/http"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /schedules", h.handleCreateSchedule)
	mux.HandleFunc("POST /schedules/link", h.handleCreateDefaultLink)
	mux.HandleFunc("POST /schedules/address", h.handleCreateDefaultAddress)
	mux.HandleFunc("POST /lessons", h.handleCreateLesson)
	mux.HandleFunc("POST /lessons/link", h.handleCreateLessonLink)
	mux.HandleFunc("POST /lessons/address", h.handleCreateLessonAddress)
	mux.HandleFunc("GET /lessons/upcoming", h.handleGetUpcomingLesson)
	mux.HandleFunc("GET /lessons/week", h.handleGetUpcomingWeek)
	// mux.HandleFunc("PUT ")
}

func (h *Handler) handleCreateSchedule(w http.ResponseWriter, r *http.Request) {}

func (h *Handler) handleCreateDefaultLink(w http.ResponseWriter, r *http.Request) {}

func (h *Handler) handleCreateDefaultAddress(w http.ResponseWriter, r *http.Request) {}

func (h *Handler) handleCreateLesson(w http.ResponseWriter, r *http.Request) {}

func (h *Handler) handleCreateLessonLink(w http.ResponseWriter, r *http.Request) {}

func (h *Handler) handleCreateLessonAddress(w http.ResponseWriter, r *http.Request) {}

func (h *Handler) handleGetUpcomingLesson(w http.ResponseWriter, r *http.Request) {}

func (h *Handler) handleGetUpcomingWeek(w http.ResponseWriter, r *http.Request) {}
