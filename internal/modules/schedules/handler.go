package schedules

import (
	httpx "api/internal/platform"
	"api/internal/platform/optional"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error, msg string) {
	switch {
	case errors.Is(err, ErrStudentNotFound), errors.Is(err, ErrScheduleNotFound),
		errors.Is(err, ErrLessonNotFound), errors.Is(err, ErrNoUpcomingLesson):
		http.Error(w, err.Error(), http.StatusNotFound)

	case errors.Is(err, ErrLessonNotScheduled), errors.Is(err, ErrLessonAlreadyScheduled), errors.Is(err, ErrNoBillingProfile):
		http.Error(w, err.Error(), http.StatusConflict)

	case errors.Is(err, ErrScheduleStudentMismatch), errors.Is(err, ErrInvalidDateRange), errors.Is(err, ErrInvalidMonth):
		http.Error(w, err.Error(), http.StatusBadRequest)

	default:
		slog.ErrorContext(r.Context(), msg, "error", err)
		http.Error(w, msg, http.StatusInternalServerError)
	}
}

func toScheduleResponse(schedule Schedule) ScheduleResponse {
	return ScheduleResponse{
		ID:                schedule.ID,
		StudentID:         schedule.StudentID,
		DayOfWeek:         schedule.DayOfWeek,
		StartTime:         schedule.StartTime.Format("15:04"),
		Timezone:          schedule.Timezone,
		DurationMins:      schedule.DurationMins,
		Format:            schedule.Format,
		DefaultOnlineLink: schedule.DefaultOnlineLink,
		DefaultAddress:    (*AddressBody)(schedule.DefaultAddress),
	}
}

func toLessonResponse(lesson Lesson) LessonResponse {
	return LessonResponse{
		ID:            lesson.ID,
		ScheduleID:    lesson.ScheduleID,
		StudentID:     lesson.StudentID,
		ScheduledDate: lesson.ScheduledDate,
		Timezone:      lesson.Timezone,
		DurationMins:  lesson.DurationMins,
		Status:        lesson.Status,
		Notes:         lesson.Notes,
		Format:        lesson.Format,
		OnlineLink:    lesson.OnlineLink,
		Address:       (*AddressBody)(lesson.Address),
		CreatedAt:     lesson.CreatedAt,
		UpdatedAt:     lesson.UpdatedAt,
	}
}

func toLessonResponses(lessons []Lesson) []LessonResponse {
	response := make([]LessonResponse, 0, len(lessons))
	for _, lesson := range lessons {
		response = append(response, toLessonResponse(lesson))
	}
	return response
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// Schedules
	mux.HandleFunc("POST /schedules", h.handleCreateSchedule)
	mux.HandleFunc("GET /schedules/{id}", h.handleGetSchedule)
	mux.HandleFunc("PATCH /schedules/{id}", h.handlePatchSchedule)
	mux.HandleFunc("DELETE /schedules/{id}", h.handleDeleteSchedule)
	mux.HandleFunc("PUT /schedules/{id}/link", h.handleSetDefaultLink)
	mux.HandleFunc("PUT /schedules/{id}/address", h.handleSetDefaultAddress)

	// Lessons
	mux.HandleFunc("POST /lessons", h.handleCreateLesson)
	mux.HandleFunc("POST /lessons/month", h.handleCreateLessonsForMonth)
	mux.HandleFunc("GET /lessons", h.handleListLessons)
	mux.HandleFunc("GET /lessons/upcoming", h.handleGetUpcomingLesson)
	mux.HandleFunc("GET /lessons/{id}", h.handleGetLesson)
	mux.HandleFunc("PUT /lessons/{id}/link", h.handleSetLessonLink)
	mux.HandleFunc("PUT /lessons/{id}/address", h.handleSetLessonAddress)
	mux.HandleFunc("PUT /lessons/{id}/notes", h.handleUpdateLessonNotes)
	mux.HandleFunc("PUT /lessons/{id}/format", h.handleChangeLessonFormat)
	mux.HandleFunc("PUT /lessons/{id}/duration", h.handleChangeLessonDuration)
	mux.HandleFunc("POST /lessons/{id}/reschedule", h.handleRescheduleLesson)
	mux.HandleFunc("POST /lessons/{id}/complete", h.handleCompleteLesson)
	mux.HandleFunc("POST /lessons/{id}/cancel", h.handleCancelLesson)
	mux.HandleFunc("POST /lessons/{id}/no-show", h.handleNoShowLesson)
	mux.HandleFunc("POST /lessons/{id}/reopen", h.handleReopenLesson)

	// One student's schedules and lessons
	mux.HandleFunc("GET /students/{id}/schedules", h.handleListStudentSchedules)
	mux.HandleFunc("GET /students/{id}/lessons", h.handleListStudentLessons)
	mux.HandleFunc("GET /students/{id}/lessons/upcoming", h.handleGetStudentUpcomingLesson)
	mux.HandleFunc("POST /students/{id}/lessons/cancel", h.handleCancelFutureLessons)
}

func (h *Handler) handleCreateSchedule(w http.ResponseWriter, r *http.Request) {
	body, ok := httpx.ReadBody[CreateScheduleRequest](w, r)
	if !ok {
		return
	}
	startTime, _ := time.Parse("15:04", body.StartTime) // Validate already checked it

	schedule, err := h.service.CreateSchedule(r.Context(), CreateScheduleInput{
		StudentID:         body.StudentID,
		DayOfWeek:         body.DayOfWeek,
		StartTime:         startTime,
		Timezone:          body.Timezone,
		DurationMins:      body.DurationMins,
		Format:            body.Format,
		DefaultOnlineLink: body.DefaultOnlineLink,
		DefaultAddress:    (*Address)(body.DefaultAddress),
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to create schedule")
		return
	}

	httpx.WriteJSON(w, r, http.StatusCreated, toScheduleResponse(schedule))
}

func (h *Handler) handleGetSchedule(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadID(w, r, "id", "schedule")
	if !ok {
		return
	}

	schedule, err := h.service.GetSchedule(r.Context(), id)
	if err != nil {
		h.writeError(w, r, err, "Failed to get schedule")
		return
	}

	httpx.WriteJSON(w, r, http.StatusOK, toScheduleResponse(schedule))
}

func (h *Handler) handlePatchSchedule(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadID(w, r, "id", "schedule")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[PatchScheduleRequest](w, r)
	if !ok {
		return
	}

	var startTime optional.Optional[time.Time]
	if body.StartTime.IsPresent() {
		parsed, _ := time.Parse("15:04", *body.StartTime.Value) // Validate already checked it
		startTime = optional.Optional[time.Time]{Value: &parsed, IsSet: true}
	}

	schedule, err := h.service.UpdateSchedule(r.Context(), UpdateScheduleInput{
		ID:           id,
		DayOfWeek:    body.DayOfWeek,
		StartTime:    startTime,
		Timezone:     body.Timezone,
		DurationMins: body.DurationMins,
		Format:       body.Format,
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to update schedule")
		return
	}

	httpx.WriteJSON(w, r, http.StatusOK, toScheduleResponse(schedule))
}

func (h *Handler) handleDeleteSchedule(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadID(w, r, "id", "schedule")
	if !ok {
		return
	}

	if err := h.service.DeleteSchedule(r.Context(), id); err != nil {
		h.writeError(w, r, err, "Failed to delete schedule")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleSetDefaultLink(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadID(w, r, "id", "schedule")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[SetOnlineLinkRequest](w, r)
	if !ok {
		return
	}

	if err := h.service.SetDefaultOnlineLink(r.Context(), id, body.Link); err != nil {
		h.writeError(w, r, err, "Failed to set default link")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleSetDefaultAddress(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadID(w, r, "id", "schedule")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[AddressBody](w, r)
	if !ok {
		return
	}

	if err := h.service.SetDefaultAddress(r.Context(), id, Address(body)); err != nil {
		h.writeError(w, r, err, "Failed to set default address")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleCreateLesson(w http.ResponseWriter, r *http.Request) {
	body, ok := httpx.ReadBody[CreateLessonRequest](w, r)
	if !ok {
		return
	}

	lesson, err := h.service.CreateLesson(r.Context(), CreateLessonInput{
		ScheduleID:    body.ScheduleID,
		StudentID:     body.StudentID,
		ScheduledDate: body.ScheduledDate,
		Timezone:      body.Timezone,
		DurationMins:  body.DurationMins,
		Status:        body.Status,
		Notes:         body.Notes,
		Format:        body.Format,
		OnlineLink:    body.OnlineLink,
		Address:       (*Address)(body.Address),
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to create lesson")
		return
	}

	httpx.WriteJSON(w, r, http.StatusCreated, toLessonResponse(lesson))
}

// handleCreateLessonsForMonth can partly succeed, because the service saves
// each student separately. If some lessons were created, it returns them with
// incomplete set to true and logs what went wrong
func (h *Handler) handleCreateLessonsForMonth(w http.ResponseWriter, r *http.Request) {
	body, ok := httpx.ReadBody[CreateLessonsForMonthRequest](w, r)
	if !ok {
		return
	}

	lessons, err := h.service.CreateLessonsForMonth(r.Context(), body.Year, time.Month(body.Month), body.StudentID)
	if err != nil && len(lessons) == 0 {
		h.writeError(w, r, err, "Failed to create lessons")
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "Failed to create some lessons", "error", err)
	}

	httpx.WriteJSON(w, r, http.StatusOK, CreateLessonsForMonthResponse{
		Lessons:    toLessonResponses(lessons),
		Incomplete: err != nil,
	})
}

func (h *Handler) handleListLessons(w http.ResponseWriter, r *http.Request) {
	startsAt, ok := readTimeQuery(w, r, "starts_at")
	if !ok {
		return
	}
	endsAt, ok := readTimeQuery(w, r, "ends_at")
	if !ok {
		return
	}

	lessons, err := h.service.ListLessonsBetween(r.Context(), startsAt, endsAt)
	if err != nil {
		h.writeError(w, r, err, "Failed to list lessons")
		return
	}

	httpx.WriteJSON(w, r, http.StatusOK, toLessonResponses(lessons))
}

func (h *Handler) handleGetUpcomingLesson(w http.ResponseWriter, r *http.Request) {
	lesson, err := h.service.GetUpcomingLesson(r.Context())
	if err != nil {
		h.writeError(w, r, err, "Failed to get upcoming lesson")
		return
	}

	httpx.WriteJSON(w, r, http.StatusOK, toLessonResponse(lesson))
}

func (h *Handler) handleGetLesson(w http.ResponseWriter, r *http.Request) {
	h.respondWithLesson(w, r, h.service.GetLesson, "Failed to get lesson")
}

func (h *Handler) handleCompleteLesson(w http.ResponseWriter, r *http.Request) {
	h.respondWithLesson(w, r, h.service.CompleteLesson, "Failed to complete lesson")
}

func (h *Handler) handleNoShowLesson(w http.ResponseWriter, r *http.Request) {
	h.respondWithLesson(w, r, h.service.NoShowLesson, "Failed to mark lesson as a no-show")
}

func (h *Handler) handleReopenLesson(w http.ResponseWriter, r *http.Request) {
	h.respondWithLesson(w, r, h.service.ReopenLesson, "Failed to reopen lesson")
}

func (h *Handler) handleCancelLesson(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadID(w, r, "id", "lesson")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[CancelLessonRequest](w, r)
	if !ok {
		return
	}

	lesson, err := h.service.CancelLesson(r.Context(), id, body.CancelledBy)
	if err != nil {
		h.writeError(w, r, err, "Failed to cancel lesson")
		return
	}

	httpx.WriteJSON(w, r, http.StatusOK, toLessonResponse(lesson))
}

func (h *Handler) handleRescheduleLesson(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadID(w, r, "id", "lesson")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[RescheduleLessonRequest](w, r)
	if !ok {
		return
	}

	lesson, err := h.service.RescheduleLesson(r.Context(), id, body.ScheduledDate)
	if err != nil {
		h.writeError(w, r, err, "Failed to reschedule lesson")
		return
	}

	httpx.WriteJSON(w, r, http.StatusOK, toLessonResponse(lesson))
}

func (h *Handler) handleChangeLessonFormat(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadID(w, r, "id", "lesson")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[ChangeLessonFormatRequest](w, r)
	if !ok {
		return
	}

	lesson, err := h.service.ChangeLessonFormat(r.Context(), id, body.Format)
	if err != nil {
		h.writeError(w, r, err, "Failed to change lesson format")
		return
	}

	httpx.WriteJSON(w, r, http.StatusOK, toLessonResponse(lesson))
}

func (h *Handler) handleChangeLessonDuration(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadID(w, r, "id", "lesson")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[ChangeLessonDurationRequest](w, r)
	if !ok {
		return
	}

	lesson, err := h.service.ChangeLessonDuration(r.Context(), id, body.DurationMins)
	if err != nil {
		h.writeError(w, r, err, "Failed to change lesson duration")
		return
	}

	httpx.WriteJSON(w, r, http.StatusOK, toLessonResponse(lesson))
}

func (h *Handler) handleUpdateLessonNotes(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadID(w, r, "id", "lesson")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[UpdateLessonNotesRequest](w, r)
	if !ok {
		return
	}

	lesson, err := h.service.UpdateLessonNotes(r.Context(), id, body.Notes.Value)
	if err != nil {
		h.writeError(w, r, err, "Failed to update lesson notes")
		return
	}

	httpx.WriteJSON(w, r, http.StatusOK, toLessonResponse(lesson))
}

func (h *Handler) handleSetLessonLink(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadID(w, r, "id", "lesson")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[SetOnlineLinkRequest](w, r)
	if !ok {
		return
	}

	if err := h.service.SetLessonOnlineLink(r.Context(), id, body.Link); err != nil {
		h.writeError(w, r, err, "Failed to set lesson link")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleSetLessonAddress(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadID(w, r, "id", "lesson")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[AddressBody](w, r)
	if !ok {
		return
	}

	if err := h.service.SetLessonAddress(r.Context(), id, Address(body)); err != nil {
		h.writeError(w, r, err, "Failed to set lesson address")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleListStudentSchedules(w http.ResponseWriter, r *http.Request) {
	studentId, ok := httpx.ReadUUID(w, r, "id", "student")
	if !ok {
		return
	}

	schedules, err := h.service.ListSchedulesByStudent(r.Context(), studentId)
	if err != nil {
		h.writeError(w, r, err, "Failed to list student's schedules")
		return
	}

	response := make([]ScheduleResponse, 0, len(schedules))
	for _, schedule := range schedules {
		response = append(response, toScheduleResponse(schedule))
	}
	httpx.WriteJSON(w, r, http.StatusOK, response)
}

func (h *Handler) handleListStudentLessons(w http.ResponseWriter, r *http.Request) {
	studentId, ok := httpx.ReadUUID(w, r, "id", "student")
	if !ok {
		return
	}

	lessons, err := h.service.ListLessonsByStudent(r.Context(), studentId)
	if err != nil {
		h.writeError(w, r, err, "Failed to list student's lessons")
		return
	}

	httpx.WriteJSON(w, r, http.StatusOK, toLessonResponses(lessons))
}

func (h *Handler) handleGetStudentUpcomingLesson(w http.ResponseWriter, r *http.Request) {
	studentId, ok := httpx.ReadUUID(w, r, "id", "student")
	if !ok {
		return
	}

	lesson, err := h.service.GetUpcomingLessonForStudent(r.Context(), studentId)
	if err != nil {
		h.writeError(w, r, err, "Failed to get student's upcoming lesson")
		return
	}

	httpx.WriteJSON(w, r, http.StatusOK, toLessonResponse(lesson))
}

func (h *Handler) handleCancelFutureLessons(w http.ResponseWriter, r *http.Request) {
	studentId, ok := httpx.ReadUUID(w, r, "id", "student")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[CancelFutureLessonsRequest](w, r)
	if !ok {
		return
	}

	from := time.Now()
	if body.From != nil {
		from = *body.From
	}

	cancelled, err := h.service.CancelFutureLessons(r.Context(), studentId, from, body.CancelledBy)
	if err != nil {
		h.writeError(w, r, err, "Failed to cancel future lessons")
		return
	}

	httpx.WriteJSON(w, r, http.StatusOK, CancelFutureLessonsResponse{Cancelled: cancelled})
}

// respondWithLesson handles the routes that take a lesson id and no body, and
// return the lesson
func (h *Handler) respondWithLesson(w http.ResponseWriter, r *http.Request, action func(context.Context, int64) (Lesson, error), msg string) {
	id, ok := httpx.ReadID(w, r, "id", "lesson")
	if !ok {
		return
	}

	lesson, err := action(r.Context(), id)
	if err != nil {
		h.writeError(w, r, err, msg)
		return
	}

	httpx.WriteJSON(w, r, http.StatusOK, toLessonResponse(lesson))
}

// readTimeQuery reads a time from the query string, e.g. ?starts_at=2027-01-04T08:00:00Z
func readTimeQuery(w http.ResponseWriter, r *http.Request, name string) (value time.Time, ok bool) {
	value, err := time.Parse(time.RFC3339, r.URL.Query().Get(name))
	if err != nil {
		http.Error(w, name+" is required and must look like 2027-01-04T08:00:00Z", http.StatusBadRequest)
		return time.Time{}, false
	}
	return value, true
}
