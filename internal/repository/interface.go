package repository

import (
	"context"

	bookM "github.com/GEtBUsyliVn/booking/internal/model/booking"
	"github.com/GEtBUsyliVn/booking/internal/model/room"
	"github.com/GEtBUsyliVn/booking/internal/repository/entity"
	"github.com/google/uuid"
)

type Repository interface {
	Atomic(ctx context.Context, fn func(r Repository) error) (err error)
	CreateRoom(ctx context.Context, room *entity.Room) error
	RoomsList(ctx context.Context, f *room.RoomsFilter) ([]*entity.Room, error)
	GetRoom(ctx context.Context, id int) (*entity.Room, error)
	LockRoom(ctx context.Context, roomId int)
	DeleteRoom(ctx context.Context, id uuid.UUID) error
	UpdateRoom(ctx context.Context, room *entity.Room) error
	CreateBooking(ctx context.Context, booking *entity.Booking) error
	BookingList(ctx context.Context, f *bookM.BookingFilter) ([]*entity.Booking, error)
	DeleteBooking(ctx context.Context, status string, id uuid.UUID) error
	GetBooking(ctx context.Context, id uuid.UUID) *entity.Booking
	UpdateBooking(ctx context.Context, booking *entity.Booking) error
	CreateUser(ctx context.Context, user *entity.User) error
	GetUsers(ctx context.Context) ([]*entity.User, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
	GetUser(ctx context.Context, email string) (*entity.User, error)
}
