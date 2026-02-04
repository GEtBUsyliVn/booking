package handler

import (
	"errors"
	"net/http"

	loginM "github.com/GEtBUsyliVn/booking/internal/model/login"
	"github.com/GEtBUsyliVn/booking/internal/rest"
	loginR "github.com/GEtBUsyliVn/booking/internal/rest/models/login"
	"github.com/GEtBUsyliVn/booking/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AuthHandler struct {
	log  *zap.Logger
	srvc *service.ServiceBasic
}

func NewAuthHandler(log *zap.Logger, srvc *service.ServiceBasic) *AuthHandler {
	return &AuthHandler{
		log:  log.Named("auth_handler"),
		srvc: srvc,
	}
}

func (a *AuthHandler) Auth(c *gin.Context) {
	req := &loginR.LoginRest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.log.Error("failed to bind login request", zap.Error(err))
		c.JSON(http.StatusBadRequest, rest.ErrValidate(err))
		return
	}
	login := loginM.Login{}
	login.BindRestLogin(req)
	token, err := a.srvc.Auth(c, &login)
	if err != nil {
		a.log.Error("failed to authenticate user", zap.Error(err))
		if errors.Is(err, service.ErrInvalidCredentials) {
			c.JSON(http.StatusBadRequest, rest.Err("invalid email or password"))
			return
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, "")
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}
