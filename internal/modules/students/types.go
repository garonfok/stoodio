package students

import (
	"api/internal/platform/optional"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type CreateStudentRequest struct {
	FirstName  string  `json:"first_name"`
	LastName   *string `json:"last_name"`
	Instrument string  `json:"instrument"`
	Email      *string `json:"email"`
}
type CreateStudentResponse struct {
	Id         uuid.UUID `json:"id"`
	FirstName  string    `json:"first_name"`
	LastName   *string   `json:"last_name"`
	Instrument string    `json:"instrument"`
	Email      *string   `json:"email"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
}
type CreateStudentInput struct {
	FirstName  string
	LastName   *string
	Instrument string
	Email      *string
}
type Student struct {
	Id         uuid.UUID
	FirstName  string
	LastName   *string
	Instrument string
	Email      *string
	Parents    []Parent
	IsActive   bool
	CreatedAt  time.Time
}

type DeletedStudent struct {
	Id        uuid.UUID
	DeletedAt time.Time
}
type CreateParentRequest struct {
	ID          uuid.UUID `json:"id"`
	FirstName   string    `json:"first_name"`
	LastName    *string   `json:"last_name"`
	Email       *string   `json:"email"`
	PhoneNumber *string   `json:"phone_number"`
}
type CreateParentResponse struct {
	ID          uuid.UUID `json:"id"`
	FirstName   string    `json:"first_name"`
	LastName    *string   `json:"last_name"`
	Email       *string   `json:"email"`
	PhoneNumber *string   `json:"phone_number"`
}
type CreateParentInput struct {
	StudentId   uuid.UUID
	FirstName   string
	LastName    *string
	Email       *string
	PhoneNumber *string
}
type Parent struct {
	Id          uuid.UUID `json:"id"`
	FirstName   string    `json:"first_name"`
	LastName    *string   `json:"last_name"`
	Email       *string   `json:"email"`
	PhoneNumber *string   `json:"phone_number"`
}
type CreateStudentStatusRequest struct {
	IsActive *bool `json:"is_active"`
}
type CreateStudentStatusResponse struct {
	StudentId uuid.UUID `json:"student_id"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}
type StudentStatus struct {
	ID        int64
	StudentID uuid.UUID
	IsActive  bool
	CreatedAt time.Time
}
type CreateStudentStatusInput struct {
	StudentID uuid.UUID
	IsActive  bool
}
type GetStudentsResponse struct {
	ID         uuid.UUID `json:"id"`
	FirstName  string    `json:"first_name"`
	LastName   *string   `json:"last_name"`
	Instrument string    `json:"instrument"`
	Email      *string   `json:"email"`
	IsActive   bool      `json:"is_active"`
}
type GetStudentResponse struct {
	ID         uuid.UUID `json:"id"`
	FirstName  string    `json:"first_name"`
	LastName   *string   `json:"last_name"`
	Instrument string    `json:"instrument"`
	Email      *string   `json:"email"`
	IsActive   bool      `json:"is_active"`
	Parents    []Parent  `json:"parents"`
	CreatedAt  time.Time `json:"created_at"`
}
type PatchStudentRequest struct {
	FirstName  optional.Optional[string] `json:"first_name"`
	LastName   optional.Optional[string] `json:"last_name"`
	Instrument optional.Optional[string] `json:"instrument"`
	Email      optional.Optional[string] `json:"email"`
}

type PatchStudentResponse struct {
	FirstName  string  `json:"first_name"`
	LastName   *string `json:"last_name"`
	Instrument string  `json:"instrument"`
	Email      *string `json:"email"`
}
type UpdateStudentInput struct {
	Id         uuid.UUID
	FirstName  optional.Optional[string]
	LastName   optional.Optional[string]
	Instrument optional.Optional[string]
	Email      optional.Optional[string]
}
type PatchParentRequest struct {
	FirstName   optional.Optional[string] `json:"first_name"`
	LastName    optional.Optional[string] `json:"last_name"`
	PhoneNumber optional.Optional[string] `json:"phone_number"`
	Email       optional.Optional[string] `json:"email"`
}
type UpdateParentInput struct {
	Id          uuid.UUID
	FirstName   optional.Optional[string]
	LastName    optional.Optional[string]
	PhoneNumber optional.Optional[string]
	Email       optional.Optional[string]
}
type PatchParentResponse struct {
	FirstName   string  `json:"first_name"`
	LastName    *string `json:"last_name"`
	PhoneNumber *string `json:"phone_number"`
	Email       *string `json:"email"`
}

type DeleteParentRequest struct {
	StudentId uuid.UUID `json:"student_id"`
}

type DeleteParentInput struct {
	StudentId uuid.UUID
	ParentId  uuid.UUID
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
