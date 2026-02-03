package service

import (
	"context"

	"github.com/GEtBUsyliVn/booking/internal/model/booking"
	"github.com/GEtBUsyliVn/booking/internal/model/room"
	"github.com/google/uuid"
)

type Service interface {
	CreateRoom(ctx context.Context, room *room.Room) error
	GetRooms(ctx context.Context, f *room.RoomsFilter) ([]room.Room, error)
	GetRoom(ctx context.Context, id uuid.UUID) (*room.Room, error)
	DeleteRoom(ctx context.Context, id uuid.UUID) error
	UpdateRoom(ctx context.Context, room *room.Room) error
	CreateBooking(ctx context.Context, booking *booking.Booking) error
	GetBookings(ctx context.Context, f *booking.BookingFilter) ([]*booking.Booking, error)
	GetBooking(ctx context.Context, id uuid.UUID) (*booking.Booking, error)
	CancelBooking(ctx context.Context, id uuid.UUID) error
}
