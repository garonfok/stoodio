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
	var requestBody CreateStudentRequest
	if err := decodeJSON(w, r, &requestBody); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	if err := requestBody.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	input := CreateStudentInput{
		FirstName:  requestBody.FirstName,
		LastName:   requestBody.LastName,
		Instrument: requestBody.Instrument,
		Email:      requestBody.Email,
	}

	student, err := h.service.CreateStudent(r.Context(), input)
	if err != nil {
		h.writeError(w, r, err, "Failed to create student")
		return
	}

	responseBody := CreateStudentResponse{
		Id:         student.Id,
		FirstName:  student.FirstName,
		LastName:   student.LastName,
		Instrument: student.Instrument,
		Email:      student.Email,
		IsActive:   student.IsActive,
		CreatedAt:  student.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(responseBody); err != nil {
		slog.ErrorContext(r.Context(), "encode response", "error", err)
	}
}
func (h *Handler) handleCreateParent(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	studentId, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid student ID format", http.StatusBadRequest)
		return
	}

	var requestBody CreateParentRequest
	if err := decodeJSON(w, r, &requestBody); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	if err := requestBody.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	input := CreateParentInput{
		StudentId:   studentId,
		FirstName:   requestBody.FirstName,
		LastName:    requestBody.LastName,
		Email:       requestBody.Email,
		PhoneNumber: requestBody.PhoneNumber,
	}

	parent, err := h.service.AddParent(r.Context(), input)
	if err != nil {
		h.writeError(w, r, err, "Failed to create parent")
		return
	}
	responseBody := CreateParentResponse{
		ID:          parent.Id,
		FirstName:   parent.FirstName,
		LastName:    parent.LastName,
		Email:       parent.Email,
		PhoneNumber: parent.PhoneNumber,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(responseBody); err != nil {
		slog.ErrorContext(r.Context(), "encode response", "error", err)
	}
}
func (h *Handler) handleSetStatus(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	studentId, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid student ID format", http.StatusBadRequest)
		return
	}
	var requestBody CreateStudentStatusRequest
	if err := decodeJSON(w, r, &requestBody); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	if err := requestBody.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	input := CreateStudentStatusInput{
		StudentID: studentId,
		IsActive:  *requestBody.IsActive,
	}
	result, err := h.service.SetStudentStatus(r.Context(), input)
	if err != nil {
		h.writeError(w, r, err, "Failed to create student status")
		return
	}
	responseBody := CreateStudentStatusResponse{
		StudentId: result.StudentID,
		IsActive:  result.IsActive,
		CreatedAt: result.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(responseBody); err != nil {
		slog.ErrorContext(r.Context(), "encode response", "error", err)
	}
}
func (h *Handler) handleGetStudents(w http.ResponseWriter, r *http.Request) {
	students, err := h.service.GetStudents(r.Context())
	if err != nil {
		h.writeError(w, r, err, "Failed to get students")
		return
	}
	responseBody := make([]GetStudentsResponse, 0, len(students))
	for _, student := range students {
		responseBody = append(responseBody, GetStudentsResponse{
			ID:         student.Id,
			FirstName:  student.FirstName,
			LastName:   student.LastName,
			Instrument: student.Instrument,
			Email:      student.Email,
			IsActive:   student.IsActive,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(responseBody); err != nil {
		slog.ErrorContext(r.Context(), "encode students", "error", err)
	}
}
func (h *Handler) handleGetStudent(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid student ID format", http.StatusBadRequest)
		return
	}
	student, err := h.service.GetStudent(r.Context(), id)
	if err != nil {
		h.writeError(w, r, err, "Failed to get student")
		return
	}

	responseBody := GetStudentResponse{
		ID:         student.Id,
		FirstName:  student.FirstName,
		LastName:   student.LastName,
		Instrument: student.Instrument,
		Email:      student.Email,
		IsActive:   student.IsActive,
		Parents:    student.Parents,
		CreatedAt:  student.CreatedAt,
	}
	if responseBody.Parents == nil {
		responseBody.Parents = []Parent{}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(responseBody); err != nil {
		slog.ErrorContext(r.Context(), "encode response", "error", err)
	}
}
func (h *Handler) handlePatchStudent(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid student ID format", http.StatusBadRequest)
		return
	}

	var requestBody PatchStudentRequest
	if err := decodeJSON(w, r, &requestBody); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	if err := requestBody.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	input := UpdateStudentInput{
		Id:         id,
		FirstName:  requestBody.FirstName,
		LastName:   requestBody.LastName,
		Instrument: requestBody.Instrument,
		Email:      requestBody.Email,
	}

	student, err := h.service.PatchStudent(r.Context(), input)

	if err != nil {
		h.writeError(w, r, err, "Failed to update student")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	responseBody := PatchStudentResponse{
		FirstName:  student.FirstName,
		LastName:   student.LastName,
		Instrument: student.Instrument,
		Email:      student.Email,
	}

	if err := json.NewEncoder(w).Encode(responseBody); err != nil {
		slog.ErrorContext(r.Context(), "encode response", "error", err)
	}
}
func (h *Handler) handlePatchParent(w http.ResponseWriter, r *http.Request) {
	_ = r.PathValue("studentId")
	parentIdStr := r.PathValue("parentId")
	parentId, err := uuid.Parse(parentIdStr)
	if err != nil {
		http.Error(w, "Invalid parent ID format", http.StatusBadRequest)
		return
	}

	var requestBody PatchParentRequest
	if err := decodeJSON(w, r, &requestBody); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	if err := requestBody.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	input := UpdateParentInput{
		Id:          parentId,
		FirstName:   requestBody.FirstName,
		LastName:    requestBody.LastName,
		Email:       requestBody.Email,
		PhoneNumber: requestBody.PhoneNumber,
	}

	parent, err := h.service.PatchParent(r.Context(), input)

	if err != nil {
		h.writeError(w, r, err, "Failed to update parent")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	responseBody := PatchParentResponse{
		FirstName:   parent.FirstName,
		LastName:    parent.LastName,
		Email:       parent.Email,
		PhoneNumber: parent.PhoneNumber,
	}

	if err := json.NewEncoder(w).Encode(responseBody); err != nil {
		slog.ErrorContext(r.Context(), "encode response", "error", err)
	}
}
func (h *Handler) handleDeleteStudent(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid student ID format", http.StatusBadRequest)
		return
	}
	_, err = h.service.DeleteStudent(r.Context(), id)
	if err != nil {
		h.writeError(w, r, err, "Failed to delete student")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *Handler) handleDeleteParent(w http.ResponseWriter, r *http.Request) {
	studentIdStr := r.PathValue("studentId")
	parentIdStr := r.PathValue("parentId")
	studentId, err := uuid.Parse(studentIdStr)
	if err != nil {
		http.Error(w, "Invalid student ID", http.StatusBadRequest)
		return
	}
	parentId, err := uuid.Parse(parentIdStr)
	if err != nil {
		http.Error(w, "Invalid parent ID", http.StatusBadRequest)
		return
	}

	input := DeleteParentInput{
		StudentId: studentId,
		ParentId:  parentId,
	}
	err = h.service.DeleteParent(r.Context(), input)
	if err != nil {
		h.writeError(w, r, err, "Failed to delete parent")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
