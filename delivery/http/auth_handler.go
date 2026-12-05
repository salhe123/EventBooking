package http

import "github.com/gin-gonic/gin"

func (a *API) register(c *gin.Context) {
	var req struct {
		Email       string `json:"email"`
		Password    string `json:"password"`
		FullName    string `json:"full_name"`
		Role        string `json:"role"`
		DisplayName string `json:"display_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "validation", "request body must be JSON")
		return
	}
	me, err := a.auth.Register(c.Request.Context(), req.Email, req.Password, req.FullName, req.Role, req.DisplayName)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(201, me)
}

func (a *API) login(c *gin.Context) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "validation", "request body must be JSON")
		return
	}
	session, err := a.auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, session)
}

func (a *API) me(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	me, err := a.auth.Me(c.Request.Context(), actor.UserID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, me)
}

func (a *API) updateMe(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	var req struct {
		FullName string `json:"full_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "validation", "request body must be JSON")
		return
	}
	me, err := a.auth.UpdateProfile(c.Request.Context(), actor, req.FullName)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, me)
}
