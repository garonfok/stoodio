package students

import (
	"api/internal/platform/optional"
	"time"

	"github.com/google/uuid"
)

type Student struct {
	ID         uuid.UUID
	FirstName  string
	LastName   *string
	Instrument string
	Email      *string
	IsActive   bool
	Parents    []Parent // nil when listing students
	CreatedAt  time.Time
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
	FirstName  string
	LastName   *string
	Instrument string
	Email      *string
}

type UpdateStudentInput struct {
	FirstName  optional.Optional[string]
	LastName   optional.Optional[string]
	Instrument optional.Optional[string]
	Email      optional.Optional[string]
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
	FirstName  string  `json:"first_name"`
	LastName   *string `json:"last_name"`
	Instrument string  `json:"instrument"`
	Email      *string `json:"email"`
}

type PatchStudentRequest struct {
	FirstName  optional.Optional[string] `json:"first_name"`
	LastName   optional.Optional[string] `json:"last_name"`
	Instrument optional.Optional[string] `json:"instrument"`
	Email      optional.Optional[string] `json:"email"`
}

type StudentResponse struct {
	ID         uuid.UUID        `json:"id"`
	FirstName  string           `json:"first_name"`
	LastName   *string          `json:"last_name"`
	Instrument string           `json:"instrument"`
	Email      *string          `json:"email"`
	IsActive   bool             `json:"is_active"`
	Parents    []ParentResponse `json:"parents,omitzero"` // left out when listing students
	CreatedAt  time.Time        `json:"created_at"`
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

type SetStatusRequest struct {
	IsActive *bool `json:"is_active"` // a pointer, so leaving it out isn't false
}

type StudentStatusResponse struct {
	StudentID uuid.UUID `json:"student_id"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}
