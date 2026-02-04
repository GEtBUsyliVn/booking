package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/GEtBUsyliVn/booking/internal/model"
	bookM "github.com/GEtBUsyliVn/booking/internal/model/booking"
	roomM "github.com/GEtBUsyliVn/booking/internal/model/room"
	"github.com/GEtBUsyliVn/booking/internal/repository"
	"github.com/GEtBUsyliVn/booking/internal/repository/entity"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

type RepositoryBasic struct {
	db  sqlx.ExtContext
	log *zap.Logger
}

func NewRepository(db *sqlx.DB, log *zap.Logger) *RepositoryBasic {
	return &RepositoryBasic{
		db:  db,
		log: log.Named("storage"),
	}
}

func (r *RepositoryBasic) Atomic(ctx context.Context, fn func(r repository.Repository) error) (err error) {
	tx, err := r.db.(*sqlx.DB).BeginTxx(ctx, &sql.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			r.log.Debug("rollback tx on panic")

			_ = tx.Rollback()

			r.log.Panic("panic", zap.Any("reason", p))
		}
		if err != nil {
			r.log.Debug("rollback tx")

			if rbErr := tx.Rollback(); rbErr != nil {
				err = fmt.Errorf("tx: %w rollback: %w", err, rbErr)
			}
		} else {
			err = tx.Commit()
		}
	}()

	err = fn(&RepositoryBasic{db: tx, log: r.log})

	return
}

func (r *RepositoryBasic) CreateRoom(ctx context.Context, room *entity.Room) error {
	_, err := sqlx.NamedExecContext(ctx, r.db,
		`INSERT INTO rooms (name,capacity,floor,equipment)
		 VALUES (:name,:capacity,:floor,:equipment)`, room)
	return err
}

func (r *RepositoryBasic) RoomsList(ctx context.Context, f *roomM.RoomsFilter) ([]*entity.Room, error) {
	query := `
	SELECT r.id, r.name, r.capacity, r.floor, r.equipment, r.status, r.created_at, r.updated_at
	FROM rooms r
	WHERE
	CASE WHEN $1 = 0 THEN TRUE ELSE r.status = $1 END
  	AND CASE WHEN array_length($2::int[], 1) IS NULL THEN TRUE ELSE r.floor = ANY($2) END
  	AND CASE WHEN array_length($3::int[], 1) IS NULL THEN TRUE ELSE r.capacity = ANY($3) END
  	AND CASE WHEN array_length($4::text[], 1) IS NULL THEN TRUE ELSE r.name = ANY($4) END
	ORDER BY r.name
	`
	var rooms []*entity.Room
	err := sqlx.SelectContext(ctx, r.db, &rooms, query, f.Status, f.Floors, f.Capacity, f.Names)
	if err != nil {
		return nil, fmt.Errorf("select rooms: %w", err)
	}
	return rooms, nil
}

func (r *RepositoryBasic) GetRoom(ctx context.Context, id int) (*entity.Room, error) {
	query := `SELECT r.id, r.name, r.capacity,r.floor,r.equipment,r.status,r.created_at,r.updated_at 
			  FROM rooms r WHERE r.id=$1`
	var rooms entity.Room
	err := sqlx.GetContext(ctx, r.db, &rooms, query, id)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, repository.ErrNotFound
	}

	return &rooms, err
}

func (r *RepositoryBasic) LockRoom(ctx context.Context, roomId int) {
	q := `SELECT r.id, r.name, r.capacity, r.floor, r.equipment, r.status, r.created_at, r.updated_at
		  FROM rooms r
		  WHERE r.id = $1
		  FOR UPDATE;`
	var room entity.Room
	_ = sqlx.GetContext(ctx, r.db, &room, q, roomId)
}

func (r *RepositoryBasic) DeleteRoom(ctx context.Context, id uuid.UUID) error {

	res, err := r.db.ExecContext(ctx, "UPDATE rooms SET status = $1, updated_at = $2 WHERE id = $3",
		3, time.Now(), id)
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}

	if affected == 0 {
		return repository.ErrNotFound
	}

	return nil

}

func (r *RepositoryBasic) UpdateRoom(ctx context.Context, room *entity.Room) error {
	res, err := sqlx.NamedExecContext(ctx, r.db,
		`UPDATE rooms SET name = :name, capacity = :capacity, floor = :floor, equipment = :equipment,status = :status,
                 updated_at = :updated_at WHERE id = :id`, room)
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}

	if affected == 0 {
		return repository.ErrNotFound
	}

	return nil
}

func (r *RepositoryBasic) CreateBooking(ctx context.Context, booking *entity.Booking) error {
	const insQ = `
        INSERT INTO bookings (
            id, room_id, user_id, title, description,
            start_time, end_time, status, attendees_count
        ) VALUES (
            :id, :room_id, :user_id, :title, :description,
            :start_time, :end_time, :status, :attendees_count
        )
    `
	_, err := sqlx.NamedExecContext(ctx, r.db, insQ, booking)
	return err
}

func (r *RepositoryBasic) BookingList(ctx context.Context, f *bookM.BookingFilter) ([]*entity.Booking, error) {
	query := `
		SELECT b.id, b.room_id, b.user_id, b.title, b.description, b.start_time, b.end_time,
       b.status, b.attendees_count, b.created_at, b.updated_at, b.version
		FROM bookings b
		WHERE
  		CASE WHEN $1 = 0 THEN TRUE ELSE b.room_id = $1 END
  		AND
		CASE WHEN $2 = '' OR $3 = '' THEN TRUE ELSE b.status in ($2,$3) END
  		AND b.start_time < $5
		AND b.end_time   > $4
		AND
		CASE WHEN $6 = false THEN TRUE ELSE b.status !=$7 END
`
	var bookings []*entity.Booking
	err := sqlx.SelectContext(ctx, r.db, &bookings, query, f.RoomId,
		f.StatusPending, f.StatusActive, f.StartTime, f.EndTime, f.NotCanceled, model.StatusCanceled)
	if err != nil {
		return nil, fmt.Errorf("select bookings: %w", err)
	}
	return bookings, nil
}

func (r *RepositoryBasic) DeleteBooking(ctx context.Context, status string, id uuid.UUID) error {

	res, err := r.db.ExecContext(ctx, "UPDATE bookings SET status = $1, updated_at = $2 WHERE id = $3",
		status, time.Now(), id)
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}

	if affected == 0 {
		return repository.ErrNotFound
	}

	return nil

}

func (r *RepositoryBasic) GetBooking(ctx context.Context, id uuid.UUID) *entity.Booking {
	query := `SELECT b.id, b.room_id, b.user_id, b.title, b.description, b.start_time, b.end_time,
			  b.status, b.attendees_count, b.created_at, b.updated_at, b.version
			  FROM bookings b 
			  WHERE b.id=$1

			  `
	var booking entity.Booking
	_ = sqlx.GetContext(ctx, r.db, &booking, query, id)
	r.log.Info("get booking from storage", zap.Any("booking", booking))
	return &booking
}

func (r *RepositoryBasic) UpdateBooking(ctx context.Context, booking *entity.Booking) error {
	res, err := sqlx.NamedExecContext(ctx, r.db,
		`UPDATE bookings SET room_id = :room_id, user_id = :user_id, title = :title, description = :description,
				 start_time = :start_time, end_time = :end_time, status = :status, attendees_count = :attendees_count,
				 updated_at = :updated_at, version = :version WHERE id = :id`, booking)
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}

	if affected == 0 {
		return repository.ErrNotFound
	}

	return nil
}

func (r *RepositoryBasic) CreateUser(ctx context.Context, user *entity.User) error {
	_, err := sqlx.NamedExecContext(ctx, r.db,
		`INSERT INTO users (id, email,role, password)
		 VALUES (:id, :email,:role, :password)`, user)
	return err
}

func (r *RepositoryBasic) GetUsers(ctx context.Context) ([]*entity.User, error) {
	query := `SELECT u.id, u.email, u.role, u.password FROM users u`
	var users []*entity.User
	err := sqlx.SelectContext(ctx, r.db, &users, query)
	if err != nil {
		return nil, fmt.Errorf("select users: %w", err)
	}
	return users, nil
}

func (r *RepositoryBasic) DeleteUser(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}

	if affected == 0 {
		return repository.ErrNotFound
	}

	return nil

}

func (r *RepositoryBasic) GetUser(ctx context.Context, email string) (*entity.User, error) {
	query := `SELECT u.id, u.email, u.role, u.password
				FROM users u
				WHERE u.email = $1`
	var user entity.User
	err := sqlx.GetContext(ctx, r.db, &user, query, email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	return &user, err
}
