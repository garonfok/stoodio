package students

import (
	"api/internal/platform/optional"
	"time"

	"github.com/google/uuid"
)

type Student struct {
	ID          uuid.UUID
	FirstName   string
	LastName    *string
	Instrument  string
	Email       *string
	PhoneNumber *string
	Notes       *string
	IsActive    bool
	Parents     []Parent // the first is the primary contact
	CreatedAt   time.Time
}

type Parent struct {
	ID          uuid.UUID
	FirstName   string
	LastName    *string
	Email       *string
	PhoneNumber *string
}

type StudentStatus struct {
	StudentID uuid.UUID
	IsActive  bool
	CreatedAt time.Time
}

type CreateStudentInput struct {
	FirstName   string
	LastName    *string
	Instrument  string
	Email       *string
	PhoneNumber *string
	Notes       *string
}

type UpdateStudentInput struct {
	FirstName   optional.Optional[string]
	LastName    optional.Optional[string]
	Instrument  optional.Optional[string]
	Email       optional.Optional[string]
	PhoneNumber optional.Optional[string]
	Notes       optional.Optional[string]
}

type CreateParentInput struct {
	FirstName   string
	LastName    *string
	Email       *string
	PhoneNumber *string
}

type UpdateParentInput struct {
	FirstName   optional.Optional[string]
	LastName    optional.Optional[string]
	Email       optional.Optional[string]
	PhoneNumber optional.Optional[string]
}

// ---------------------------------------------------------------------------
// HTTP requests and responses (handler only)
// ---------------------------------------------------------------------------

type CreateStudentRequest struct {
	FirstName   string  `json:"first_name"`
	LastName    *string `json:"last_name"`
	Instrument  string  `json:"instrument"`
	Email       *string `json:"email"`
	PhoneNumber *string `json:"phone_number"`
	Notes       *string `json:"notes"`
}

type PatchStudentRequest struct {
	FirstName   optional.Optional[string] `json:"first_name"`
	LastName    optional.Optional[string] `json:"last_name"`
	Instrument  optional.Optional[string] `json:"instrument"`
	Email       optional.Optional[string] `json:"email"`
	PhoneNumber optional.Optional[string] `json:"phone_number"`
	Notes       optional.Optional[string] `json:"notes"`
}

type StudentResponse struct {
	ID          uuid.UUID        `json:"id"`
	FirstName   string           `json:"first_name"`
	LastName    *string          `json:"last_name"`
	Instrument  string           `json:"instrument"`
	Email       *string          `json:"email"`
	PhoneNumber *string          `json:"phone_number"`
	Notes       *string          `json:"notes"`
	IsActive    bool             `json:"is_active"`
	Parents     []ParentResponse `json:"parents"` // the first is the primary contact
	CreatedAt   time.Time        `json:"created_at"`
}

type CreateParentRequest struct {
	FirstName   string  `json:"first_name"`
	LastName    *string `json:"last_name"`
	Email       *string `json:"email"`
	PhoneNumber *string `json:"phone_number"`
}

type PatchParentRequest struct {
	FirstName   optional.Optional[string] `json:"first_name"`
	LastName    optional.Optional[string] `json:"last_name"`
	Email       optional.Optional[string] `json:"email"`
	PhoneNumber optional.Optional[string] `json:"phone_number"`
}

type ParentResponse struct {
	ID          uuid.UUID `json:"id"`
	FirstName   string    `json:"first_name"`
	LastName    *string   `json:"last_name"`
	Email       *string   `json:"email"`
	PhoneNumber *string   `json:"phone_number"`
}

type SetParentOrderRequest struct {
	ParentIDs []uuid.UUID `json:"parent_ids"` // all of the student's parents, primary contact first
}

type SetStatusRequest struct {
	IsActive *bool `json:"is_active"` // a pointer, so leaving it out isn't false
}

type StudentStatusResponse struct {
	StudentID uuid.UUID `json:"student_id"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}
