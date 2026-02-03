package booking

import (
	"time"

	"github.com/GEtBUsyliVn/booking/internal/repository/entity"
	"github.com/GEtBUsyliVn/booking/internal/rest/models/booking"
	"github.com/google/uuid"
)

type Booking struct {
	Id             uuid.UUID
	RoomId         int
	UserId         uuid.UUID
	Title          string
	Description    string
	StartTime      time.Time
	EndTime        time.Time
	Status         string
	AttendeesCount int
	CreatedAt      time.Time
	UpdatedAt      time.Time
	//CanceledAt     time.Time
	Version int
}

func (b *Booking) Entity() *entity.Booking {
	return &entity.Booking{
		Id:             b.Id,
		RoomId:         b.RoomId,
		UserId:         b.UserId,
		Title:          b.Title,
		Description:    b.Description,
		StartTime:      b.StartTime.UTC().Truncate(time.Second),
		EndTime:        b.EndTime.UTC().Truncate(time.Second),
		Status:         b.Status,
		AttendeesCount: b.AttendeesCount,
		CreatedAt:      b.CreatedAt.UTC().Truncate(time.Second),
		UpdatedAt:      b.UpdatedAt.UTC().Truncate(time.Second),
		//CanceledAt:     b.CanceledAt,
		Version: b.Version,
	}
}

func (b *Booking) BindRestCreate(req *booking.CreateBookingRequest) {
	b.RoomId = req.RoomId
	b.UserId = req.UserId
	b.Title = req.Title
	b.Description = req.Description
	b.StartTime = req.StartTime.UTC().Truncate(time.Second)
	b.EndTime = req.EndTime.UTC().Truncate(time.Second)
	b.AttendeesCount = req.AttendeesCount
}

func (b *Booking) Rest() *booking.BookingRest {
	return &booking.BookingRest{
		Id:             b.Id,
		RoomId:         b.RoomId,
		UserId:         b.UserId,
		Title:          b.Title,
		Description:    b.Description,
		StartTime:      b.StartTime.UTC().Truncate(time.Second),
		EndTime:        b.EndTime.UTC().Truncate(time.Second),
		Status:         b.Status,
		AttendeesCount: b.AttendeesCount,
		CreatedAt:      b.CreatedAt.UTC().Truncate(time.Second),
		UpdatedAt:      b.UpdatedAt.UTC().Truncate(time.Second),
		//CanceledAt:     b.CanceledAt.UTC().Truncate(time.Second),
		Version: b.Version,
	}
}

func (b *Booking) Bind(r *entity.Booking) {
	b.Id = r.Id
	b.RoomId = r.RoomId
	b.UserId = r.UserId
	b.Title = r.Title
	b.Description = r.Description
	b.StartTime = r.StartTime
	b.EndTime = r.EndTime
	b.Status = r.Status
	b.AttendeesCount = r.AttendeesCount
	b.CreatedAt = r.CreatedAt
	b.UpdatedAt = r.UpdatedAt
	//b.CanceledAt = r.CanceledAt
	b.Version = r.Version
}

func (b *Booking) BindRestUpdate(bk *booking.UpdateBookingRequest) {
	if bk.RoomId != 0 {
		b.RoomId = bk.RoomId
	}

	if bk.Title != "" {
		b.Title = bk.Title
	}
	if bk.Description != "" {
		b.Description = bk.Description
	}
	if !bk.StartTime.IsZero() {
		b.StartTime = bk.StartTime.UTC().Truncate(time.Second)
	}
	if !bk.EndTime.IsZero() {
		b.EndTime = bk.EndTime.UTC().Truncate(time.Second)
	}
}
