package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/domain"
)

func (a *API) listEvents(c *gin.Context) {
	from, err := parseTimeQuery(c.Query("from"))
	if err != nil {
		writeError(c, err)
		return
	}
	to, err := parseTimeQuery(c.Query("to"))
	if err != nil {
		writeError(c, err)
		return
	}
	page := pageQuery(c)
	events, total, err := a.events.ListPublished(c.Request.Context(), domain.EventFilter{
		Query: c.Query("q"), Category: c.Query("category"), From: from, To: to,
	}, page)
	if err != nil {
		writeError(c, err)
		return
	}
	writePage(c, page, total, events)
}

func (a *API) getEvent(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var actorPtr *domain.Actor
	if actor, exists := currentActor(c); exists {
		actorPtr = &actor
	}
	event, err := a.events.Get(c.Request.Context(), actorPtr, id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, event)
}

func (a *API) createEvent(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	in, ok := bindEvent(c)
	if !ok {
		return
	}
	event, err := a.events.Create(c.Request.Context(), actor, in)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(201, event)
}

func (a *API) updateEvent(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	in, ok := bindEvent(c)
	if !ok {
		return
	}
	event, err := a.events.Update(c.Request.Context(), actor, id, in)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, event)
}

func (a *API) publishEvent(c *gin.Context) { a.changeEvent(c, true) }

func (a *API) cancelEvent(c *gin.Context) { a.changeEvent(c, false) }

func (a *API) changeEvent(c *gin.Context, publish bool) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var (
		event domain.Event
		err   error
	)
	if publish {
		event, err = a.events.Publish(c.Request.Context(), actor, id)
	} else {
		event, err = a.events.Cancel(c.Request.Context(), actor, id)
	}
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, event)
}

func (a *API) myEvents(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	page := pageQuery(c)
	events, total, err := a.events.ListMine(c.Request.Context(), actor, page)
	if err != nil {
		writeError(c, err)
		return
	}
	writePage(c, page, total, events)
}

func (a *API) listTicketTypes(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	types, err := a.events.ListTicketTypes(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, gin.H{"data": types})
}

func (a *API) createTicketType(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	eventID, ok := pathID(c, "id")
	if !ok {
		return
	}
	in, ok := bindTicket(c)
	if !ok {
		return
	}
	ticket, err := a.events.CreateTicketType(c.Request.Context(), actor, eventID, in)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(201, ticket)
}

func (a *API) updateTicketType(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	in, ok := bindTicket(c)
	if !ok {
		return
	}
	ticket, err := a.events.UpdateTicketType(c.Request.Context(), actor, id, in)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, ticket)
}

func (a *API) assignedEvents(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	events, err := a.events.ListAssigned(c.Request.Context(), actor)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, gin.H{"data": events})
}

func (a *API) listStaff(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	staff, err := a.events.ListStaff(c.Request.Context(), actor)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, gin.H{"data": staff})
}

func (a *API) createStaff(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	var req struct {
		Kind     string      `json:"kind"`
		Email    string      `json:"email"`
		Password string      `json:"password"`
		FullName string      `json:"full_name"`
		EventIDs []uuid.UUID `json:"event_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "validation", "request body must be JSON")
		return
	}
	staff, err := a.events.CreateStaff(c.Request.Context(), actor, req.Kind, req.Email, req.Password, req.FullName, req.EventIDs)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(201, staff)
}

func (a *API) assignStaff(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req struct {
		EventIDs []uuid.UUID `json:"event_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "validation", "request body must be JSON")
		return
	}
	staff, err := a.events.AssignStaff(c.Request.Context(), actor, id, req.EventIDs)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, staff)
}
