package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/application"
	"github.com/salhe123/EventBooking/domain"
)

type eventBody struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Venue       string `json:"venue"`
	StartsAt    string `json:"starts_at"`
	EndsAt      string `json:"ends_at"`
	ImageURL    string `json:"image_url"`
}

type ticketBody struct {
	Name           string `json:"name"`
	PriceCents     int64  `json:"price_cents"`
	TotalQuantity  int    `json:"total_quantity"`
	SaleStartsAt   string `json:"sale_starts_at"`
	SaleEndsAt     string `json:"sale_ends_at"`
	MaxPerPurchase int    `json:"max_per_purchase"`
}

func pathID(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		fail(c, 400, "validation", "invalid id")
		return uuid.Nil, false
	}
	return id, true
}

func bindEvent(c *gin.Context) (application.EventInput, bool) {
	var req eventBody
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "validation", "request body must be JSON")
		return application.EventInput{}, false
	}
	starts, err := parseTimeQuery(req.StartsAt)
	if err != nil || starts == nil {
		fail(c, 400, "validation", "starts_at must be an RFC3339 timestamp")
		return application.EventInput{}, false
	}
	ends, err := parseTimeQuery(req.EndsAt)
	if err != nil || ends == nil {
		fail(c, 400, "validation", "ends_at must be an RFC3339 timestamp")
		return application.EventInput{}, false
	}
	return application.EventInput{
		Title: req.Title, Description: req.Description, Category: req.Category, Venue: req.Venue,
		StartsAt: *starts, EndsAt: *ends, ImageURL: req.ImageURL,
	}, true
}

func bindTicket(c *gin.Context) (application.TicketTypeInput, bool) {
	var req ticketBody
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "validation", "request body must be JSON")
		return application.TicketTypeInput{}, false
	}
	starts, err := parseTimeQuery(req.SaleStartsAt)
	if err != nil || starts == nil {
		fail(c, 400, "validation", "sale_starts_at must be an RFC3339 timestamp")
		return application.TicketTypeInput{}, false
	}
	ends, err := parseTimeQuery(req.SaleEndsAt)
	if err != nil || ends == nil {
		fail(c, 400, "validation", "sale_ends_at must be an RFC3339 timestamp")
		return application.TicketTypeInput{}, false
	}
	return application.TicketTypeInput{
		Name: req.Name, PriceCents: req.PriceCents, TotalQuantity: req.TotalQuantity,
		SaleStartsAt: *starts, SaleEndsAt: *ends, MaxPerPurchase: req.MaxPerPurchase,
	}, true
}

func bindSale(c *gin.Context) (uuid.UUID, []domain.SaleLine, bool) {
	var req struct {
		EventID uuid.UUID `json:"event_id"`
		Items   []struct {
			TicketTypeID uuid.UUID `json:"ticket_type_id"`
			Quantity     int       `json:"quantity"`
		} `json:"items"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "validation", "request body must be JSON")
		return uuid.Nil, nil, false
	}
	if req.EventID == uuid.Nil {
		fail(c, 400, "validation", "event_id is required")
		return uuid.Nil, nil, false
	}
	lines := make([]domain.SaleLine, 0, len(req.Items))
	for _, item := range req.Items {
		lines = append(lines, domain.SaleLine{TicketTypeID: item.TicketTypeID, Quantity: item.Quantity})
	}
	return req.EventID, lines, true
}
