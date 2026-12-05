package http

import (
	"strings"

	"github.com/gin-gonic/gin"
	qr "github.com/salhe123/EventBooking/infrastructure/qrcode"
)

func (a *API) createBooking(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	eventID, lines, ok := bindSale(c)
	if !ok {
		return
	}
	detail, err := a.sales.CreateBooking(c.Request.Context(), actor, eventID, lines)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(201, detail)
}

func (a *API) listBookings(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	page := pageQuery(c)
	items, total, err := a.sales.ListBookings(c.Request.Context(), actor, page)
	if err != nil {
		writeError(c, err)
		return
	}
	writePage(c, page, total, items)
}

func (a *API) getBooking(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	detail, err := a.sales.GetBooking(c.Request.Context(), actor, id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, detail)
}

func (a *API) refundBooking(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	detail, err := a.sales.Refund(c.Request.Context(), actor, id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, detail)
}

func (a *API) listNotices(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	items, err := a.sales.ListNotices(c.Request.Context(), actor)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, gin.H{"data": items})
}

func (a *API) initiatePayment(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	payment, err := a.sales.InitiatePayment(c.Request.Context(), actor, id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(201, payment)
}

func (a *API) simulatePayment(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req struct {
		Outcome string `json:"outcome"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "validation", "request body must be JSON")
		return
	}
	outcome := strings.ToLower(req.Outcome)
	if outcome != "success" && outcome != "failure" {
		fail(c, 400, "validation", "outcome must be success or failure")
		return
	}
	detail, err := a.sales.SimulatePayment(c.Request.Context(), actor, id, outcome == "success")
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, detail)
}

func (a *API) posSale(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	eventID, lines, ok := bindSale(c)
	if !ok {
		return
	}
	detail, err := a.sales.POSSale(c.Request.Context(), actor, eventID, lines)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(201, detail)
}

func (a *API) posSales(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	page := pageQuery(c)
	items, total, err := a.sales.ListPOSSales(c.Request.Context(), actor, page)
	if err != nil {
		writeError(c, err)
		return
	}
	writePage(c, page, total, items)
}

func (a *API) listTickets(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	tickets, err := a.sales.ListTickets(c.Request.Context(), actor)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, gin.H{"data": tickets})
}

func (a *API) getTicket(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	ticket, err := a.sales.GetTicket(c.Request.Context(), actor, id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, ticket)
}

func (a *API) ticketQR(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	ticket, err := a.sales.GetTicket(c.Request.Context(), actor, id)
	if err != nil {
		writeError(c, err)
		return
	}
	png, err := qr.PNG(ticket.PublicToken)
	if err != nil {
		writeError(c, err)
		return
	}
	c.Data(200, "image/png", png)
}

func (a *API) validateTicket(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	var req struct {
		Token string `json:"token"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "validation", "request body must be JSON")
		return
	}
	result, err := a.sales.Validate(c.Request.Context(), actor, strings.TrimSpace(req.Token))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, result)
}

func (a *API) attendance(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	rows, err := a.sales.ListAttendance(c.Request.Context(), actor, id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, gin.H{"data": rows})
}
