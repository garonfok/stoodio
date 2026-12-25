package students

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error, msg string) {
	switch {
	case errors.Is(err, ErrStudentNotFound), errors.Is(err, ErrParentNotFound):
		http.Error(w, "Not found", http.StatusNotFound)

	default:
		slog.ErrorContext(r.Context(), msg, "error", err)
		http.Error(w, msg, http.StatusInternalServerError)
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /students", h.handleCreateStudent)
	mux.HandleFunc("POST /students/{id}/parents", h.handleCreateParent)
	mux.HandleFunc("POST /students/{id}/status", h.handleSetStatus)
	mux.HandleFunc("GET /students", h.handleGetStudents)
	mux.HandleFunc("GET /students/{id}", h.handleGetStudent)
	mux.HandleFunc("PATCH /students/{id}", h.handlePatchStudent)
	mux.HandleFunc("DELETE /students/{id}", h.handleDeleteStudent)
	mux.HandleFunc("PATCH /students/{studentId}/parents/{parentId}", h.handlePatchParent)
	mux.HandleFunc("DELETE /students/{studentId}/parents/{parentId}", h.handleDeleteParent)
}

func (h *Handler) handleCreateStudent(w http.ResponseWriter, r *http.Request) {
	body, ok := readBody[CreateStudentRequest](w, r)
	if !ok {
		return
	}

	student, err := h.service.CreateStudent(r.Context(), CreateStudentInput{
		FirstName:  body.FirstName,
		LastName:   body.LastName,
		Instrument: body.Instrument,
		Email:      body.Email,
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to create student")
		return
	}

	writeJSON(w, r, http.StatusCreated, CreateStudentResponse{
		Id:         student.Id,
		FirstName:  student.FirstName,
		LastName:   student.LastName,
		Instrument: student.Instrument,
		Email:      student.Email,
		IsActive:   student.IsActive,
		CreatedAt:  student.CreatedAt,
	})
}

func (h *Handler) handleCreateParent(w http.ResponseWriter, r *http.Request) {
	studentId, ok := readID(w, r, "id", "student")
	if !ok {
		return
	}
	body, ok := readBody[CreateParentRequest](w, r)
	if !ok {
		return
	}

	parent, err := h.service.AddParent(r.Context(), CreateParentInput{
		StudentId:   studentId,
		FirstName:   body.FirstName,
		LastName:    body.LastName,
		Email:       body.Email,
		PhoneNumber: body.PhoneNumber,
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to create parent")
		return
	}

	writeJSON(w, r, http.StatusCreated, CreateParentResponse{
		ID:          parent.Id,
		FirstName:   parent.FirstName,
		LastName:    parent.LastName,
		Email:       parent.Email,
		PhoneNumber: parent.PhoneNumber,
	})
}

func (h *Handler) handleSetStatus(w http.ResponseWriter, r *http.Request) {
	studentId, ok := readID(w, r, "id", "student")
	if !ok {
		return
	}
	body, ok := readBody[CreateStudentStatusRequest](w, r)
	if !ok {
		return
	}

	status, err := h.service.SetStudentStatus(r.Context(), CreateStudentStatusInput{
		StudentID: studentId,
		IsActive:  *body.IsActive,
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to create student status")
		return
	}

	writeJSON(w, r, http.StatusCreated, CreateStudentStatusResponse{
		StudentId: status.StudentID,
		IsActive:  status.IsActive,
		CreatedAt: status.CreatedAt,
	})
}

func (h *Handler) handleGetStudents(w http.ResponseWriter, r *http.Request) {
	students, err := h.service.GetStudents(r.Context())
	if err != nil {
		h.writeError(w, r, err, "Failed to get students")
		return
	}

	response := make([]GetStudentsResponse, 0, len(students))
	for _, student := range students {
		response = append(response, GetStudentsResponse{
			ID:         student.Id,
			FirstName:  student.FirstName,
			LastName:   student.LastName,
			Instrument: student.Instrument,
			Email:      student.Email,
			IsActive:   student.IsActive,
		})
	}
	writeJSON(w, r, http.StatusOK, response)
}

func (h *Handler) handleGetStudent(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r, "id", "student")
	if !ok {
		return
	}

	student, err := h.service.GetStudent(r.Context(), id)
	if err != nil {
		h.writeError(w, r, err, "Failed to get student")
		return
	}

	writeJSON(w, r, http.StatusOK, GetStudentResponse{
		ID:         student.Id,
		FirstName:  student.FirstName,
		LastName:   student.LastName,
		Instrument: student.Instrument,
		Email:      student.Email,
		IsActive:   student.IsActive,
		Parents:    student.Parents,
		CreatedAt:  student.CreatedAt,
	})
}

func (h *Handler) handlePatchStudent(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r, "id", "student")
	if !ok {
		return
	}
	body, ok := readBody[PatchStudentRequest](w, r)
	if !ok {
		return
	}

	student, err := h.service.PatchStudent(r.Context(), UpdateStudentInput{
		Id:         id,
		FirstName:  body.FirstName,
		LastName:   body.LastName,
		Instrument: body.Instrument,
		Email:      body.Email,
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to update student")
		return
	}

	writeJSON(w, r, http.StatusOK, PatchStudentResponse{
		FirstName:  student.FirstName,
		LastName:   student.LastName,
		Instrument: student.Instrument,
		Email:      student.Email,
	})
}

func (h *Handler) handlePatchParent(w http.ResponseWriter, r *http.Request) {
	parentId, ok := readID(w, r, "parentId", "parent")
	if !ok {
		return
	}
	body, ok := readBody[PatchParentRequest](w, r)
	if !ok {
		return
	}

	parent, err := h.service.PatchParent(r.Context(), UpdateParentInput{
		Id:          parentId,
		FirstName:   body.FirstName,
		LastName:    body.LastName,
		Email:       body.Email,
		PhoneNumber: body.PhoneNumber,
	})
	if err != nil {
		h.writeError(w, r, err, "Failed to update parent")
		return
	}

	writeJSON(w, r, http.StatusOK, PatchParentResponse{
		FirstName:   parent.FirstName,
		LastName:    parent.LastName,
		Email:       parent.Email,
		PhoneNumber: parent.PhoneNumber,
	})
}

func (h *Handler) handleDeleteStudent(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r, "id", "student")
	if !ok {
		return
	}

	if _, err := h.service.DeleteStudent(r.Context(), id); err != nil {
		h.writeError(w, r, err, "Failed to delete student")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleDeleteParent(w http.ResponseWriter, r *http.Request) {
	studentId, ok := readID(w, r, "studentId", "student")
	if !ok {
		return
	}
	parentId, ok := readID(w, r, "parentId", "parent")
	if !ok {
		return
	}

	if err := h.service.DeleteParent(r.Context(), DeleteParentInput{StudentId: studentId, ParentId: parentId}); err != nil {
		h.writeError(w, r, err, "Failed to delete parent")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// readID and readBody write the error response themselves, so a handler only
// has to return when ok is false

func readID(w http.ResponseWriter, r *http.Request, param string, name string) (id uuid.UUID, ok bool) {
	id, err := uuid.Parse(r.PathValue(param))
	if err != nil {
		http.Error(w, "Invalid "+name+" ID format", http.StatusBadRequest)
		return uuid.Nil, false
	}
	return id, true
}

func readBody[T interface{ Validate() error }](w http.ResponseWriter, r *http.Request) (body T, ok bool) {
	if err := decodeJSON(w, r, &body); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return body, false
	}
	if err := body.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return body, false
	}
	return body, true
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.ErrorContext(r.Context(), "encode response", "error", err)
	}
}
