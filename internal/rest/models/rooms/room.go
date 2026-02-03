package rooms

import (
	"time"
)

type CreateRoomRequest struct {
	Name         string   `json:"name" binding:"required"`
	Capacity     int      `json:"capacity" binding:"required"`
	Floor        int      `json:"floor" binding:"required"`
	EquipmentIds []string `json:"equipmentIds" binding:"required"`
}

type RoomsRest struct {
	Id        int       `json:"id"`
	Name      string    `json:"name"`
	Capacity  int       `json:"capacity"`
	Floor     int       `json:"floor"`
	Equipment []string  `json:"equipment"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"created_At"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type UpdateRoomRequest struct {
	Name         string   `json:"name"`
	Capacity     int      `json:"capacity"`
	Floor        int      `json:"floor"`
	EquipmentIds []string `json:"equipmentIds"`
	Status       int      `json:"status"`
}
