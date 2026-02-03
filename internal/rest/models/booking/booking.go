package booking

import (
	"time"

	"github.com/google/uuid"
)

type CreateBookingRequest struct {
	RoomId         int       `json:"room_id" binding:"required"`
	UserId         uuid.UUID `json:"user_id" binding:"required"`
	Title          string    `json:"title" binding:"required"`
	Description    string    `json:"description"`
	StartTime      time.Time `json:"start_time" binding:"required"`
	EndTime        time.Time `json:"end_time" bonding:"required"`
	AttendeesCount int       `json:"attendees_count" binding:"required"`
}

type BookingRest struct {
	Id             uuid.UUID `json:"id"`
	RoomId         int       `json:"room_id"`
	UserId         uuid.UUID `json:"user_id"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	StartTime      time.Time `json:"start_time"`
	EndTime        time.Time `json:"end_time"`
	Status         string    `json:"status"`
	AttendeesCount int       `json:"attendees_count"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	//CanceledAt     time.Time `json:"canceled_at"`
	Version int `json:"version"`
}

type UpdateBookingRequest struct {
	RoomId      int       `json:"room_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
}
