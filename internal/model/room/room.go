package room

import (
	"time"

	"github.com/GEtBUsyliVn/booking/internal/repository/entity"
	"github.com/GEtBUsyliVn/booking/internal/rest/models/rooms"
	"github.com/lib/pq"
)

type Room struct {
	ID        int
	Name      string
	Capacity  int
	Floor     int
	Equipment pq.StringArray
	Status    int
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (a *Room) Entity() *entity.Room {
	return &entity.Room{
		ID:        a.ID,
		Name:      a.Name,
		Capacity:  a.Capacity,
		Floor:     a.Floor,
		Equipment: a.Equipment,
		Status:    a.Status,
		CreatedAt: a.CreatedAt,
		UpdatedAt: a.UpdatedAt,
	}
}

func (a *Room) BindRestCreate(req *rooms.CreateRoomRequest) {
	a.Name = req.Name
	a.Floor = req.Floor
	a.Equipment = req.EquipmentIds
	a.Capacity = req.Capacity
}

func (a *Room) Bind(r *entity.Room) {
	a.ID = r.ID
	a.Name = r.Name
	a.Capacity = r.Capacity
	a.Floor = r.Floor
	a.Equipment = r.Equipment
	a.Status = r.Status
	a.CreatedAt = r.CreatedAt
	a.UpdatedAt = r.UpdatedAt
}

func (a *Room) Rest() *rooms.RoomsRest {
	return &rooms.RoomsRest{
		Id:        a.ID,
		Name:      a.Name,
		Capacity:  a.Capacity,
		Floor:     a.Floor,
		Equipment: a.Equipment,
		Status:    a.Status,
		CreatedAt: a.CreatedAt.UTC().Truncate(time.Second),
		UpdatedAt: a.UpdatedAt.UTC().Truncate(time.Second),
	}
}

func (a *Room) BindRestUpdate(r *rooms.UpdateRoomRequest) {
	if r.Name != "" {
		a.Name = r.Name
	}
	if r.Capacity != 0 {
		a.Capacity = r.Capacity
	}
	if r.Floor != 0 {
		a.Floor = r.Floor
	}
	if r.EquipmentIds != nil {
		a.Equipment = r.EquipmentIds
	}

	if r.Status != 0 {
		a.Status = r.Status
	}

}
