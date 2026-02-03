package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	rooms2 "github.com/GEtBUsyliVn/booking/internal/model/room"
	"github.com/GEtBUsyliVn/booking/internal/repository"
	"github.com/GEtBUsyliVn/booking/internal/rest"
	"github.com/GEtBUsyliVn/booking/internal/rest/models/rooms"
	"github.com/GEtBUsyliVn/booking/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type RoomHandler struct {
	log        *zap.Logger
	managerSvc *service.ServiceBasic
}

func NewRoomsManager(logger *zap.Logger, srvc *service.ServiceBasic) *RoomHandler {
	return &RoomHandler{
		log:        logger.Named("rooms_manager"),
		managerSvc: srvc,
	}

}

func (h *RoomHandler) CreateRoom(c *gin.Context) {
	req := &rooms.CreateRoomRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, rest.CommonError(err, "invalid request body"))
		return
	}

	room := rooms2.Room{}
	room.BindRestCreate(req)
	if err := h.managerSvc.CreateRoom(c, &room); err != nil {
		h.log.Error("failed to create room", zap.Error(err))
		c.JSON(http.StatusInternalServerError, rest.CommonError(err, "failed to create room"))
		return
	}
	r, _ := h.managerSvc.GetRoom(c, room.ID)
	c.JSON(http.StatusCreated, r.Rest())
}

func (h *RoomHandler) RoomsList(c *gin.Context) {
	req := &rooms.FilterRest{}
	if err := c.ShouldBindQuery(req); err != nil {
		c.JSON(http.StatusBadRequest, rest.CommonError(err, "invalid query parameters"))
		return
	}

	f := &rooms2.RoomsFilter{}
	f.BindRest(req)

	rms, err := h.managerSvc.GetRooms(c, f)
	if err != nil {
		h.log.Error("failed to get rooms", zap.Error(err))
		c.JSON(http.StatusInternalServerError, rest.CommonError(err, "failed to get rooms"))
		return
	}
	resp := make([]*rooms.RoomsRest, 0, len(rms))
	for _, r := range rms {
		resp = append(resp, r.Rest())
	}
	c.JSON(http.StatusOK, resp)
}

func (h *RoomHandler) GetRoom(c *gin.Context) {
	idParam := c.Param("id")

	atoi, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, rest.CommonError(fmt.Errorf("error"), "invalid room id"))
		return
	}

	room, err := h.managerSvc.GetRoom(c, atoi)
	if room == nil {
		c.JSON(http.StatusNotFound, rest.CommonError(err, "room not found"))
		return
	}
	if err != nil {
		h.log.Error("failed to get room", zap.Error(err))
		c.JSON(http.StatusInternalServerError, rest.CommonError(err, "failed to get room"))
		return
	}
	c.JSON(http.StatusOK, room.Rest())
}

func (h *RoomHandler) DeleteRoom(c *gin.Context) {
	idParam := c.Param("id")

	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, rest.CommonError(err, "invalid room id"))
		return
	}
	err = h.managerSvc.DeleteRoom(c, id)
	if err != nil {
		h.log.Error("failed to delete room", zap.Error(err))
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, rest.CommonError(err, "room not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, rest.CommonError(err, "failed to delete room"))
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *RoomHandler) UpdateRoom(c *gin.Context) {
	idParam := c.Param("id")

	atoi, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, rest.CommonError(fmt.Errorf("error"), "invalid room id"))
		return
	}

	room, err := h.managerSvc.GetRoom(c, atoi)
	if room == nil {
		c.JSON(http.StatusNotFound, rest.CommonError(err, "room not found"))
		return
	}

	req := &rooms.UpdateRoomRequest{}

	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, rest.CommonError(err, "invalid request body"))
		return
	}

	room.BindRestUpdate(req)
	err = h.managerSvc.UpdateRoom(c, room)
	if err != nil {
		h.log.Error("failed to update room", zap.Error(err))
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, rest.CommonError(err, "room not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, rest.CommonError(err, "failed to update room"))
		return
	}
	r, _ := h.managerSvc.GetRoom(c, atoi)
	c.JSON(http.StatusOK, r.Rest())
}
