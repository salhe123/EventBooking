package http

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (a *API) dashboard(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	data, err := a.dash.For(c.Request.Context(), actor)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, data)
}

func (a *API) listOrganizers(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	page := pageQuery(c)
	items, total, err := a.admin.ListOrganizers(c.Request.Context(), actor, page)
	if err != nil {
		writeError(c, err)
		return
	}
	writePage(c, page, total, items)
}

func (a *API) adminBalances(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	page := pageQuery(c)
	items, total, err := a.admin.Balances(c.Request.Context(), actor, page)
	if err != nil {
		writeError(c, err)
		return
	}
	writePage(c, page, total, items)
}

func (a *API) adminLedger(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	var organizerID *uuid.UUID
	if raw := strings.TrimSpace(c.Query("organizer_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			fail(c, 400, "validation", "organizer_id must be a UUID")
			return
		}
		organizerID = &id
	}
	page := pageQuery(c)
	lines, total, err := a.admin.Ledger(c.Request.Context(), actor, organizerID, page)
	if err != nil {
		writeError(c, err)
		return
	}
	writePage(c, page, total, lines)
}

func (a *API) approveOrganizer(c *gin.Context) { a.reviewOrganizer(c, true) }

func (a *API) rejectOrganizer(c *gin.Context) { a.reviewOrganizer(c, false) }

func (a *API) reviewOrganizer(c *gin.Context, approve bool) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req struct {
		Note string `json:"note"`
	}
	if !bindOptional(c, &req) {
		return
	}
	item, err := a.admin.ReviewOrganizer(c.Request.Context(), actor, id, approve, req.Note)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, item)
}

func (a *API) getSettings(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	settings, err := a.admin.GetSettings(c.Request.Context(), actor)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, settings)
}

func (a *API) updateSettings(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	var req struct {
		FeeBps int `json:"fee_bps"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "validation", "request body must be JSON")
		return
	}
	settings, err := a.admin.UpdateFee(c.Request.Context(), actor, req.FeeBps)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, settings)
}
