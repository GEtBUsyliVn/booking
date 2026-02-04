package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/GEtBUsyliVn/booking/internal/model"
	bookingM "github.com/GEtBUsyliVn/booking/internal/model/booking"
	"github.com/GEtBUsyliVn/booking/internal/model/login"
	roomM "github.com/GEtBUsyliVn/booking/internal/model/room"
	"github.com/GEtBUsyliVn/booking/internal/model/user"
	"github.com/GEtBUsyliVn/booking/internal/repository"
	"github.com/GEtBUsyliVn/booking/internal/repository/entity"
	"github.com/GEtBUsyliVn/booking/internal/token"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ServiceBasic struct {
	repo repository.Repository
	log  *zap.Logger
	jwt  *token.JWTMaker
}

func NewService(repo repository.Repository, log *zap.Logger, m *token.JWTMaker) *ServiceBasic {
	return &ServiceBasic{
		repo: repo,
		log:  log.Named("service"),
		jwt:  m,
	}
}

func (s *ServiceBasic) CreateRoom(ctx context.Context, room *roomM.Room) error {
	err := s.repo.Atomic(ctx, func(r repository.Repository) error {
		if err := r.CreateRoom(ctx, room.Entity()); err != nil {
			return fmt.Errorf("create room: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("atomic create room: %w", err)
	}
	return nil
}

func (s *ServiceBasic) GetRooms(ctx context.Context, f *roomM.RoomsFilter) ([]roomM.Room, error) {
	entities, err := s.repo.RoomsList(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("failed to get rooms: %w", err)
	}
	roomsList := make([]roomM.Room, 0, len(entities))
	for _, en := range entities {
		r := roomM.Room{}
		r.Bind(en)
		roomsList = append(roomsList, r)
	}
	return roomsList, nil
}

func (s *ServiceBasic) GetRoom(ctx context.Context, id int) (*roomM.Room, error) {
	r, err := s.repo.GetRoom(ctx, id)
	if err != nil {
		s.log.Error("failed to get room", zap.Error(err))
		return nil, err
	}
	s.log.Info("room info", zap.Any("room", r))
	rm := &roomM.Room{}
	rm.Bind(r)
	return rm, nil
}

func (s *ServiceBasic) DeleteRoom(ctx context.Context, id uuid.UUID) error {
	err := s.repo.Atomic(ctx, func(r repository.Repository) error {
		if err := r.DeleteRoom(ctx, id); err != nil {
			return fmt.Errorf("delete room: %w", err)
		}
		return nil
	})

	if err != nil {
		return fmt.Errorf("atomic delete room: %w", err)
	}
	return nil
}

func (s *ServiceBasic) UpdateRoom(ctx context.Context, room *roomM.Room) error {
	room.UpdatedAt = time.Now()
	err := s.repo.Atomic(ctx, func(r repository.Repository) error {
		if err := r.UpdateRoom(ctx, room.Entity()); err != nil {
			return fmt.Errorf("update room: %w", err)
		}
		return nil
	})
	if err != nil {
		s.log.Error("atomic update room", zap.Error(err))
	}
	return nil
}

func (s *ServiceBasic) CreateBooking(ctx context.Context, booking *bookingM.Booking) error {

	if booking.StartTime.Before(time.Now()) {
		return ErrBookingInPast
	}

	f := &bookingM.BookingFilter{
		RoomId:        booking.RoomId,
		StartTime:     booking.StartTime,
		EndTime:       booking.EndTime,
		StatusActive:  model.StatusActive,
		StatusPending: model.StatusPending,
	}

	booking.Id = uuid.New()
	booking.Status = "pending"
	err := s.repo.Atomic(ctx, func(r repository.Repository) error {

		r.LockRoom(ctx, booking.RoomId)

		bookingList, err := r.BookingList(ctx, f)
		if err != nil {
			s.log.Error("failed to get bookings", zap.Error(err))
			s.log.Info("BookingList db type", zap.String("t", fmt.Sprintf("%T", r)))
			return fmt.Errorf("get bookings: %w", err)
		}

		if len(bookingList) > 0 {
			return ErrBookingIntersect
		}

		if err := r.CreateBooking(ctx, booking.Entity()); err != nil {
			return fmt.Errorf("create booking: %w", err)
		}
		return nil
	})

	if err != nil {
		return fmt.Errorf("atomic create booking: %w", err)
	}
	return nil
}

func (s *ServiceBasic) GetBookings(ctx context.Context, f *bookingM.BookingFilter) ([]*bookingM.Booking, error) {
	entities, err := s.repo.BookingList(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("failed to get bookings: %w", err)
	}
	bookingList := make([]*bookingM.Booking, 0, len(entities))
	for _, en := range entities {
		b := &bookingM.Booking{}
		b.Bind(en)
		bookingList = append(bookingList, b)
	}
	return bookingList, nil
}

func (s *ServiceBasic) GetBooking(ctx context.Context, id uuid.UUID) (*bookingM.Booking, error) {
	bookingEntity := s.repo.GetBooking(ctx, id)
	s.log.Info("get booking", zap.Any("booking", bookingEntity))
	if bookingEntity == nil {
		return nil, ErrNotFound
	}
	booking := &bookingM.Booking{}
	booking.Bind(bookingEntity)
	return booking, nil

}

func (s *ServiceBasic) CancelBooking(ctx context.Context, id uuid.UUID) error {
	booking := s.repo.GetBooking(ctx, id)
	if booking == nil {
		return ErrNotFound
	}

	if booking.Status == "canceled" || booking.Status == "completed" {
		return ErrNoActiveBooking
	}

	status := "completed"
	if booking.Status == "pending" {
		status = "canceled"
	}

	err := s.repo.Atomic(ctx, func(r repository.Repository) error {
		if err := r.DeleteBooking(ctx, status, id); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrNotFound
			}
			return fmt.Errorf("cancel booking: %w", err)
		}
		return nil
	})

	if err != nil {
		return fmt.Errorf("atomic cancel booking: %w", err)
	}
	return nil
}

func (s *ServiceBasic) UpdateBooking(ctx context.Context, booking *bookingM.Booking) error {
	booking.UpdatedAt = time.Now()

	_, err := s.repo.GetRoom(ctx, booking.RoomId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrRoomNotFound
		}
		return fmt.Errorf("get room: %w", err)
	}

	bk, _ := s.GetBooking(ctx, booking.Id)

	f := &bookingM.BookingFilter{
		RoomId:        booking.RoomId,
		StartTime:     booking.StartTime,
		EndTime:       booking.EndTime,
		StatusActive:  model.StatusActive,
		StatusPending: model.StatusPending,
	}

	bookingList, err := s.repo.BookingList(ctx, f)
	if err != nil {
		s.log.Error("failed to get bookings", zap.Error(err))
		return fmt.Errorf("get bookings: %w", err)
	}
	s.log.Info("looking for booking intersections", zap.Any("found", bookingList))

	lst := make([]*entity.Booking, 0)
	for _, b := range bookingList {
		if b.Id != booking.Id {
			lst = append(lst, b)
		}
	}
	bookingList = lst
	if len(bookingList) != 0 {
		return ErrBookingIntersect
	}

	if bk.Status == "active" && !booking.StartTime.IsZero() {
		return ErrBookingStarted
	}

	err = s.repo.Atomic(ctx, func(r repository.Repository) error {
		if err := r.UpdateBooking(ctx, booking.Entity()); err != nil {
			return fmt.Errorf("update booking: %w", err)
		}
		return nil
	})
	if err != nil {
		s.log.Error("atomic update booking", zap.Error(err))
	}
	return nil
}

func (s *ServiceBasic) CreateUser(ctx context.Context, user *user.User) error {
	user.Id = uuid.New()
	err := s.repo.Atomic(ctx, func(r repository.Repository) error {
		if err := r.CreateUser(ctx, user.Entity()); err != nil {
			return fmt.Errorf("create user: %w", err)
		}
		return nil
	})

	if err != nil {
		return fmt.Errorf("atomic create user: %w", err)
	}
	return nil
}

func (s *ServiceBasic) GetUsers(ctx context.Context) ([]*user.User, error) {
	entities, err := s.repo.GetUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}
	userList := make([]*user.User, 0, len(entities))
	for _, en := range entities {
		u := &user.User{}
		u.Bind(en)
		userList = append(userList, u)
	}

	return userList, nil
}

func (s *ServiceBasic) DeleteUser(ctx context.Context, id uuid.UUID) error {
	err := s.repo.Atomic(ctx, func(r repository.Repository) error {
		if err := r.DeleteUser(ctx, id); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrNotFound
			}
			return fmt.Errorf("delete user: %w", err)
		}
		return nil
	})

	if err != nil {
		return fmt.Errorf("atomic delete user: %w", err)
	}
	return nil

}

//func (s *ServiceBasic) GetUser(ctx context.Context, id uuid.UUID) (*user.User, error) {
//
//	userEntity, err := s.repo.GetUser(ctx, f)
//	if err != nil {
//		if errors.Is(err, repository.ErrNotFound) {
//			return nil, ErrNotFound
//		}
//		return nil, fmt.Errorf("get user:%w", err)
//	}
//	u := &user.User{}
//	u.Bind(userEntity)
//	return u, nil
//}

func (s *ServiceBasic) Auth(ctx context.Context, login *login.Login) (string, error) {

	u, err := s.repo.GetUser(ctx, login.Email)

	if err != nil {
		s.log.Info(err.Error())
		if errors.Is(err, repository.ErrNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", fmt.Errorf("get user:%w", err)
	}

	usr := &user.User{}
	usr.Bind(u)

	tk, err := s.jwt.CreateToken(usr.Id, usr.Role, usr.Email)
	if err != nil {
		s.log.Error("failed to create token", zap.Error(err))
		return "", err
	}

	return tk, nil

}
