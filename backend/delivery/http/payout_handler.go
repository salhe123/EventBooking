package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/application"
)

func (a *API) ledger(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	page := pageQuery(c)
	lines, total, err := a.payouts.Ledger(c.Request.Context(), actor, page)
	if err != nil {
		writeError(c, err)
		return
	}
	writePage(c, page, total, lines)
}

func (a *API) balance(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	balance, err := a.payouts.Balance(c.Request.Context(), actor)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, balance)
}

func (a *API) payoutAccounts(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	accounts, err := a.payouts.ListAccounts(c.Request.Context(), actor)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, gin.H{"data": accounts})
}

func (a *API) createPayoutAccount(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	var req application.PayoutAccountInput
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "validation", "request body must be JSON")
		return
	}
	account, err := a.payouts.CreateAccount(c.Request.Context(), actor, req)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(201, account)
}

func (a *API) myPayouts(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	page := pageQuery(c)
	items, total, err := a.payouts.List(c.Request.Context(), actor, page)
	if err != nil {
		writeError(c, err)
		return
	}
	writePage(c, page, total, items)
}

func (a *API) requestPayout(c *gin.Context) {
	actor, ok := mustActor(c)
	if !ok {
		return
	}
	var req struct {
		PayoutAccountID uuid.UUID `json:"payout_account_id"`
		AmountCents     int64     `json:"amount_cents"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "validation", "request body must be JSON")
		return
	}
	item, err := a.payouts.Request(c.Request.Context(), actor, req.PayoutAccountID, req.AmountCents)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(201, item)
}

func (a *API) approvePayout(c *gin.Context) { a.decidePayout(c, true) }

func (a *API) rejectPayout(c *gin.Context) { a.decidePayout(c, false) }

func (a *API) decidePayout(c *gin.Context, approve bool) {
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
	item, err := a.payouts.Decide(c.Request.Context(), actor, id, approve, req.Note)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(200, item)
}
