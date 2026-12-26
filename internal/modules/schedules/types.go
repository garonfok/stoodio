package schedules

import (
	"api/internal/platform/optional"
	"time"

	"github.com/google/uuid"
)

type DayOfWeek string

const (
	DaySun DayOfWeek = "sun"
	DayMon DayOfWeek = "mon"
	DayTue DayOfWeek = "tue"
	DayWed DayOfWeek = "wed"
	DayThu DayOfWeek = "thu"
	DayFri DayOfWeek = "fri"
	DaySat DayOfWeek = "sat"
)

type LessonFormat string

const (
	FormatInPerson LessonFormat = "in_person"
	FormatOnline   LessonFormat = "online"
)

type LessonStatus string

const (
	LSScheduled          LessonStatus = "scheduled"
	LSCompleted          LessonStatus = "completed"
	LSCancelledByStudent LessonStatus = "cancelled_by_student"
	LSCancelledByTeacher LessonStatus = "cancelled_by_teacher"
	LSNoShow             LessonStatus = "no_show"
)

type CancelledBy string

const (
	CancelledByStudent CancelledBy = "student"
	CancelledByTeacher CancelledBy = "teacher"
)

type Address struct {
	Name               *string
	Line1              string
	Line2              *string
	Locality           string
	AdministrativeArea string // two-letter state code
	PostalCode         *string
}

type Schedule struct {
	ID                int64
	StudentID         uuid.UUID
	DayOfWeek         DayOfWeek
	StartTime         time.Time // only the clock time is meaningful; read it in Timezone
	Timezone          string    // IANA name, e.g. "America/Los_Angeles"
	DurationMins      int32
	Format            LessonFormat
	DefaultOnlineLink *string
	DefaultAddress    *Address
}

type Lesson struct {
	ID            int64
	ScheduleID    *int64
	StudentID     uuid.UUID
	ScheduledDate time.Time
	Timezone      string // IANA name; says which day ScheduledDate falls on
	DurationMins  int32
	Status        LessonStatus
	Notes         *string
	Format        LessonFormat
	OnlineLink    *string
	Address       *Address
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type CreateScheduleInput struct {
	StudentID         uuid.UUID
	DayOfWeek         DayOfWeek
	StartTime         time.Time
	Timezone          string
	DurationMins      *int32
	Format            LessonFormat
	DefaultOnlineLink *string
	DefaultAddress    *Address
}

type UpdateScheduleInput struct {
	ID           int64
	DayOfWeek    optional.Optional[DayOfWeek]
	StartTime    optional.Optional[time.Time]
	Timezone     optional.Optional[string]
	DurationMins optional.Optional[int32]
	Format       optional.Optional[LessonFormat]
}

type CreateLessonInput struct {
	ScheduleID    *int64
	StudentID     uuid.UUID
	ScheduledDate time.Time
	Timezone      string
	DurationMins  *int32 // nil means 60
	Status        *LessonStatus
	Notes         *string
	Format        LessonFormat
	OnlineLink    *string
	Address       *Address
}

// GeneratedLesson is what's needed to move a lesson when its schedule changes.
// OccurrenceDate is its slot: the date the schedule put it on, even if the
// lesson was rescheduled since
type GeneratedLesson struct {
	ID             int64
	Status         LessonStatus
	Format         LessonFormat
	ScheduledDate  time.Time
	Timezone       string
	DurationMins   int32
	OccurrenceDate time.Time
}

// CreateGeneratedLessonInput is a lesson created from a schedule. Both times
// must be in the schedule's timezone: OccurrenceDate keeps only the calendar date
type CreateGeneratedLessonInput struct {
	ScheduleID     int64
	StudentID      uuid.UUID
	ScheduledDate  time.Time
	Timezone       string
	DurationMins   int32
	OccurrenceDate time.Time
	Format         LessonFormat
}

type UpdateLessonInput struct {
	ID            int64
	ScheduleID    optional.Optional[int64]
	ScheduledDate optional.Optional[time.Time]
	DurationMins  optional.Optional[int32]
	Status        optional.Optional[LessonStatus]
	Notes         optional.Optional[string]
	Format        optional.Optional[LessonFormat]
}

type SetOnlineLinkInput struct {
	OwnerID int64
	Link    string
}

type UpdateAddressInput struct {
	OwnerID            int64
	Name               optional.Optional[string]
	Line1              optional.Optional[string]
	Line2              optional.Optional[string]
	Locality           optional.Optional[string]
	AdministrativeArea optional.Optional[string]
	PostalCode         optional.Optional[string]
}

type AddressBody struct {
	Name               *string `json:"name"`
	Line1              string  `json:"line_1"`
	Line2              *string `json:"line_2"`
	Locality           string  `json:"locality"`
	AdministrativeArea string  `json:"administrative_area"`
	PostalCode         *string `json:"postal_code"`
}

type PatchAddressRequest struct {
	Name               optional.Optional[string] `json:"name"`
	Line1              optional.Optional[string] `json:"line_1"`
	Line2              optional.Optional[string] `json:"line_2"`
	Locality           optional.Optional[string] `json:"locality"`
	AdministrativeArea optional.Optional[string] `json:"administrative_area"`
	PostalCode         optional.Optional[string] `json:"postal_code"`
}

type SetOnlineLinkRequest struct {
	Link string `json:"link"`
}

type CreateScheduleRequest struct {
	StudentID         uuid.UUID    `json:"student_id"`
	DayOfWeek         DayOfWeek    `json:"day_of_week"`
	StartTime         string       `json:"start_time"`
	Timezone          string       `json:"timezone"`
	DurationMins      *int32       `json:"duration_mins"`
	Format            LessonFormat `json:"lesson_format"`
	DefaultOnlineLink *string      `json:"default_online_link"`
	DefaultAddress    *AddressBody `json:"default_address"`
}

type PatchScheduleRequest struct {
	DayOfWeek    optional.Optional[DayOfWeek]    `json:"day_of_week"`
	StartTime    optional.Optional[string]       `json:"start_time"`
	Timezone     optional.Optional[string]       `json:"timezone"`
	DurationMins optional.Optional[int32]        `json:"duration_mins"`
	Format       optional.Optional[LessonFormat] `json:"lesson_format"`
}

type ScheduleResponse struct {
	ID                int64        `json:"id"`
	StudentID         uuid.UUID    `json:"student_id"`
	DayOfWeek         DayOfWeek    `json:"day_of_week"`
	StartTime         string       `json:"start_time"`
	Timezone          string       `json:"timezone"`
	DurationMins      int32        `json:"duration_mins"`
	Format            LessonFormat `json:"lesson_format"`
	DefaultOnlineLink *string      `json:"default_online_link"`
	DefaultAddress    *AddressBody `json:"default_address"`
}

type CreateLessonRequest struct {
	ScheduleID    *int64        `json:"schedule_id"`
	StudentID     uuid.UUID     `json:"student_id"`
	ScheduledDate time.Time     `json:"scheduled_date"`
	Timezone      string        `json:"timezone"`
	DurationMins  *int32        `json:"duration_mins"`
	Status        *LessonStatus `json:"status"`
	Notes         *string       `json:"notes"`
	Format        LessonFormat  `json:"lesson_format"`
	OnlineLink    *string       `json:"online_link"`
	Address       *AddressBody  `json:"address"`
}

type PatchLessonRequest struct {
	ScheduleID    optional.Optional[int64]        `json:"schedule_id"`
	ScheduledDate optional.Optional[time.Time]    `json:"scheduled_date"`
	Status        optional.Optional[LessonStatus] `json:"status"`
	Notes         optional.Optional[string]       `json:"notes"`
	Format        optional.Optional[LessonFormat] `json:"lesson_format"`
}

type LessonResponse struct {
	ID            int64        `json:"id"`
	ScheduleID    *int64       `json:"schedule_id"`
	StudentID     uuid.UUID    `json:"student_id"`
	ScheduledDate time.Time    `json:"scheduled_date"`
	Timezone      string       `json:"timezone"`
	DurationMins  int32        `json:"duration_mins"`
	Status        LessonStatus `json:"status"`
	Notes         *string      `json:"notes"`
	Format        LessonFormat `json:"lesson_format"`
	OnlineLink    *string      `json:"online_link"`
	Address       *AddressBody `json:"address"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

type CreateLessonsForMonthRequest struct {
	Year      int        `json:"year"`
	Month     int        `json:"month"`
	StudentID *uuid.UUID `json:"student_id"` // null means every active student
}

// CreateLessonsForMonthResponse has Incomplete set if some students' lessons
// couldn't be created
type CreateLessonsForMonthResponse struct {
	Lessons    []LessonResponse `json:"lessons"`
	Incomplete bool             `json:"incomplete"`
}

type RescheduleLessonRequest struct {
	ScheduledDate time.Time `json:"scheduled_date"`
}

type CancelLessonRequest struct {
	CancelledBy CancelledBy `json:"cancelled_by"`
}

type CancelFutureLessonsRequest struct {
	From        *time.Time  `json:"from"` // null means now
	CancelledBy CancelledBy `json:"cancelled_by"`
}

type CancelFutureLessonsResponse struct {
	Cancelled int `json:"cancelled"`
}

type ChangeLessonFormatRequest struct {
	Format LessonFormat `json:"lesson_format"`
}

type ChangeLessonDurationRequest struct {
	DurationMins int32 `json:"duration_mins"`
}

// UpdateLessonNotesRequest uses Optional so that leaving notes out is an error
// and only null clears them
type UpdateLessonNotesRequest struct {
	Notes optional.Optional[string] `json:"notes"`
}
