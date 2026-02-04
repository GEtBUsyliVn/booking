package booking

import (
	"time"

	"github.com/GEtBUsyliVn/booking/internal/rest/models/booking"
)

type BookingFilter struct {
	RoomId        int
	StartTime     time.Time
	EndTime       time.Time
	NotCanceled   bool
	StatusActive  string
	StatusPending string
}

func (b *BookingFilter) BindRest(req *booking.FilterRest) {
	b.RoomId = req.RoomId
	b.StartTime = req.StartTime
	b.EndTime = req.EndTime
	b.NotCanceled = req.NotCanceled
}
