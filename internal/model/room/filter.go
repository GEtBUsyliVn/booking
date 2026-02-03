package room

import (
	"github.com/GEtBUsyliVn/booking/internal/rest/models/rooms"
)

type RoomsFilter struct {
	Status   int
	Floors   []int
	Capacity []int
	Names    []string
}

func (r *RoomsFilter) BindRest(req *rooms.FilterRest) {
	r.Capacity = req.Capacity
	r.Floors = req.Floors
	r.Status = req.Status
	r.Names = req.Names
}
