package students

import (
	"api/internal/platform/httpx"
	"api/internal/platform/list"
	"errors"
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
	mux.HandleFunc("POST /students", h.handleCreateStudent)
	mux.HandleFunc("GET /students", h.handleGetStudents)
	mux.HandleFunc("GET /students/{id}", h.handleGetStudent)
	mux.HandleFunc("PATCH /students/{id}", h.handlePatchStudent)
	mux.HandleFunc("POST /students/{id}/status", h.handleSetStatus)
	mux.HandleFunc("DELETE /students/{id}", h.handleDeleteStudent)

	mux.HandleFunc("POST /students/{id}/parents", h.handleCreateParent)
	mux.HandleFunc("PUT /students/{id}/parents/order", h.handleSetParentOrder)
	mux.HandleFunc("PATCH /parents/{parentId}", h.handlePatchParent)
	mux.HandleFunc("DELETE /students/{studentId}/parents/{parentId}", h.handleDeleteParent)
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error, msg string) {
	switch {
	case errors.Is(err, ErrStudentNotFound), errors.Is(err, ErrParentNotFound):
		http.Error(w, "Not found", http.StatusNotFound)

	case errors.Is(err, ErrParentMismatch):
		http.Error(w, err.Error(), http.StatusConflict)

	default:
		slog.ErrorContext(r.Context(), msg, "error", err)
		http.Error(w, msg, http.StatusInternalServerError)
	}
}

func (h *Handler) handleCreateStudent(w http.ResponseWriter, r *http.Request) {
	body, ok := httpx.ReadBody[CreateStudentRequest](w, r)
	if !ok {
		return
	}

	student, err := h.service.CreateStudent(r.Context(), CreateStudentInput(body))
	if err != nil {
		h.writeError(w, r, err, "Failed to create student")
		return
	}
	httpx.WriteJSON(w, r, http.StatusCreated, toStudentResponse(student))
}

func (h *Handler) handleGetStudents(w http.ResponseWriter, r *http.Request) {
	students, err := h.service.GetStudents(r.Context())
	if err != nil {
		h.writeError(w, r, err, "Failed to get students")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, list.Map(students, toStudentResponse))
}

func (h *Handler) handleGetStudent(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadUUID(w, r, "id", "student")
	if !ok {
		return
	}

	student, err := h.service.GetStudent(r.Context(), id)
	if err != nil {
		h.writeError(w, r, err, "Failed to get student")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, toStudentResponse(student))
}

func (h *Handler) handlePatchStudent(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadUUID(w, r, "id", "student")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[PatchStudentRequest](w, r)
	if !ok {
		return
	}

	student, err := h.service.PatchStudent(r.Context(), id, UpdateStudentInput(body))
	if err != nil {
		h.writeError(w, r, err, "Failed to update student")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, toStudentResponse(student))
}

func (h *Handler) handleSetStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadUUID(w, r, "id", "student")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[SetStatusRequest](w, r)
	if !ok {
		return
	}

	status, err := h.service.SetStudentStatus(r.Context(), id, *body.IsActive)
	if err != nil {
		h.writeError(w, r, err, "Failed to create student status")
		return
	}
	httpx.WriteJSON(w, r, http.StatusCreated, StudentStatusResponse(status))
}

func (h *Handler) handleDeleteStudent(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.ReadUUID(w, r, "id", "student")
	if !ok {
		return
	}

	if err := h.service.DeleteStudent(r.Context(), id); err != nil {
		h.writeError(w, r, err, "Failed to delete student")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleCreateParent(w http.ResponseWriter, r *http.Request) {
	studentId, ok := httpx.ReadUUID(w, r, "id", "student")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[CreateParentRequest](w, r)
	if !ok {
		return
	}

	parent, err := h.service.AddParent(r.Context(), studentId, CreateParentInput(body))
	if err != nil {
		h.writeError(w, r, err, "Failed to create parent")
		return
	}
	httpx.WriteJSON(w, r, http.StatusCreated, toParentResponse(parent))
}

func (h *Handler) handleSetParentOrder(w http.ResponseWriter, r *http.Request) {
	studentId, ok := httpx.ReadUUID(w, r, "id", "student")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[SetParentOrderRequest](w, r)
	if !ok {
		return
	}

	if err := h.service.SetParentOrder(r.Context(), studentId, body.ParentIDs); err != nil {
		h.writeError(w, r, err, "Failed to set parent order")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handlePatchParent(w http.ResponseWriter, r *http.Request) {
	parentId, ok := httpx.ReadUUID(w, r, "parentId", "parent")
	if !ok {
		return
	}
	body, ok := httpx.ReadBody[PatchParentRequest](w, r)
	if !ok {
		return
	}

	parent, err := h.service.PatchParent(r.Context(), parentId, UpdateParentInput(body))
	if err != nil {
		h.writeError(w, r, err, "Failed to update parent")
		return
	}
	httpx.WriteJSON(w, r, http.StatusOK, toParentResponse(parent))
}

func (h *Handler) handleDeleteParent(w http.ResponseWriter, r *http.Request) {
	studentId, ok := httpx.ReadUUID(w, r, "studentId", "student")
	if !ok {
		return
	}
	parentId, ok := httpx.ReadUUID(w, r, "parentId", "parent")
	if !ok {
		return
	}

	if err := h.service.DeleteParent(r.Context(), studentId, parentId); err != nil {
		h.writeError(w, r, err, "Failed to delete parent")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toStudentResponse(student Student) StudentResponse {
	return StudentResponse{
		ID:          student.ID,
		FirstName:   student.FirstName,
		LastName:    student.LastName,
		Instrument:  student.Instrument,
		Email:       student.Email,
		PhoneNumber: student.PhoneNumber,
		Notes:       student.Notes,
		IsActive:    student.IsActive,
		Parents:     list.Map(student.Parents, toParentResponse),
		CreatedAt:   student.CreatedAt,
	}
}

func toParentResponse(parent Parent) ParentResponse {
	return ParentResponse(parent)
}
