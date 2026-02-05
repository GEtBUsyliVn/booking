package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/GEtBUsyliVn/booking/internal/rest"
	"github.com/GEtBUsyliVn/booking/internal/token"
	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func AuthMiddleware(m *token.JWTMaker, e *casbin.Enforcer, l *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		authorizationHeader := c.GetHeader(authorizationHeaderKey)

		if len(authorizationHeader) == 0 {
			err := errors.New("authorization header is not provided")
			c.AbortWithStatusJSON(http.StatusUnauthorized, rest.Err(err.Error()))
			return
		}

		fields := strings.Fields(authorizationHeader)
		if len(fields) < 2 {
			err := errors.New("invalid authorization header format")
			c.AbortWithStatusJSON(http.StatusUnauthorized, rest.Err(err.Error()))
			return
		}

		authorizationType := strings.ToLower(fields[0])
		if authorizationType != authorizationTypeBearer {
			err := fmt.Errorf("unsupported authorization type %s", authorizationType)
			c.AbortWithStatusJSON(http.StatusUnauthorized, rest.Err(err.Error()))
			return
		}

		accessToken := fields[1]
		payload, err := m.VerifyToken(accessToken)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, rest.Err(err.Error()))
			return
		}

		ok, err := e.Enforce(payload.Role, c.FullPath(), c.Request.Method)

		l.Info("authorization check ", zap.Any("result", ok),
			zap.String("role", payload.Role), zap.String("path", c.FullPath()), zap.String("method", c.Request.Method))

		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, rest.Err(err.Error()))
			return
		}
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, rest.Err("forbidden"))
			return
		}

		c.Set(claimsKey, payload)
		c.Next()
	}
}
