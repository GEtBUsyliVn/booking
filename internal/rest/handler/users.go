package handler

import (
	"errors"
	"net/http"

	userM "github.com/GEtBUsyliVn/booking/internal/model/user"
	"github.com/GEtBUsyliVn/booking/internal/rest"
	"github.com/GEtBUsyliVn/booking/internal/rest/models/user"
	"github.com/GEtBUsyliVn/booking/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type UsersHandler struct {
	log       *zap.Logger
	srvc      *service.ServiceBasic
	validator *validator.Validate
}

func NewUsersHandler(logger *zap.Logger, srvc *service.ServiceBasic, validate *validator.Validate) *UsersHandler {
	return &UsersHandler{
		log:       logger.Named("users_handler"),
		srvc:      srvc,
		validator: validate,
	}
}

func (h *UsersHandler) CreateUser(c *gin.Context) {
	req := &user.CreateUserRest{}
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusBadRequest, rest.ErrValidate(err))
		return
	}
	u := userM.User{}
	if err := h.validator.Struct(req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, rest.ErrValidate(err))
		return
	}
	u.BindRestCreate(req)
	if err := h.srvc.CreateUser(c, &u); err != nil {
		h.log.Error("failed to create user", zap.Error(err))
		c.JSON(http.StatusInternalServerError, rest.CommonError(err, "failed to create user"))
		return
	}
	c.JSON(http.StatusCreated, u.Rest())
}

func (h *UsersHandler) GetUsers(c *gin.Context) {
	cl, _ := c.Get("user")

	users, err := h.srvc.GetUsers(c)
	if err != nil {
		h.log.Error("failed to get users", zap.Error(err))
		c.JSON(http.StatusInternalServerError, rest.CommonError(err, "failed to get users"))
		return
	}
	resp := make([]*user.UserRest, 0, len(users))
	for _, u := range users {
		resp = append(resp, u.Rest())
	}
	c.JSON(http.StatusOK, cl)
}

func (h *UsersHandler) DeleteUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, rest.CommonError(err, "invalid user id"))
		return
	}

	err = h.srvc.DeleteUser(c, id)
	if err != nil {
		h.log.Error("failed to delete user", zap.Error(err))
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, rest.Err("user not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, rest.CommonError(err, "failed to delete user"))
		return
	}
	c.Status(http.StatusNoContent)
}
