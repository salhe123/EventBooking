package http

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/salhe123/EventBooking/domain"
)

const actorKey = "actor"

func (a *API) optionalAuth(c *gin.Context) {
	header := c.GetHeader("Authorization")
	if header == "" {
		c.Next()
		return
	}
	token := strings.TrimPrefix(header, "Bearer ")
	if token == header || token == "" {
		fail(c, 401, "unauthorized", "authorization header must be a Bearer token")
		return
	}
	userID, err := a.tokens.Parse(token)
	if err != nil {
		fail(c, 401, "unauthorized", "invalid or expired token")
		return
	}
	actor, err := a.auth.Actor(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.Set(actorKey, actor)
	c.Next()
}

func (a *API) requireAuth(c *gin.Context) {
	if _, ok := currentActor(c); !ok {
		fail(c, 401, "unauthorized", "authentication is required")
		return
	}
	c.Next()
}

func currentActor(c *gin.Context) (domain.Actor, bool) {
	value, ok := c.Get(actorKey)
	if !ok {
		return domain.Actor{}, false
	}
	actor, ok := value.(domain.Actor)
	return actor, ok
}

func mustActor(c *gin.Context) (domain.Actor, bool) {
	actor, ok := currentActor(c)
	if !ok {
		fail(c, 401, "unauthorized", "authentication is required")
		return domain.Actor{}, false
	}
	return actor, true
}
