package entity

import (
	"time"

	"github.com/google/uuid"
)

type Booking struct {
	Id             uuid.UUID `db:"id"`
	RoomId         int       `db:"room_id"`
	UserId         uuid.UUID `db:"user_id"`
	Title          string    `db:"title"`
	Description    string    `db:"description"`
	StartTime      time.Time `db:"start_time"`
	EndTime        time.Time `db:"end_time"`
	Status         string    `db:"status"`
	AttendeesCount int       `db:"attendees_count"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
	//CanceledAt     time.Time `db:"canceled_at"`
	Version int `db:"version"`
}
