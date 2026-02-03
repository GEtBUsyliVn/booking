package entity

import (
	"time"

	"github.com/lib/pq"
)

type Room struct {
	ID        int            `db:"id"`
	Name      string         `db:"name"`
	Capacity  int            `db:"capacity"`
	Floor     int            `db:"floor"`
	Equipment pq.StringArray `db:"equipment"`
	Status    int            `db:"status"`
	CreatedAt time.Time      `db:"created_at"`
	UpdatedAt time.Time      `db:"updated_at"`
}
