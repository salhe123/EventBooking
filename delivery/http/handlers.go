package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/salhe123/EventBooking/application"
	"github.com/salhe123/EventBooking/domain"
	qr "github.com/salhe123/EventBooking/infrastructure/qrcode"
	"github.com/swaggest/swgui/v5emb"
)

type API struct {
	auth    *application.AuthService
	events  *application.EventService
	sales   *application.SalesService
	payouts *application.PayoutService
	dash    *application.DashboardService
	admin   *application.AdminService
	tokens  application.TokenIssuer
	docs    []byte
	cors    string
}

func New(auth *application.AuthService, events *application.EventService, sales *application.SalesService, payouts *application.PayoutService, dash *application.DashboardService, admin *application.AdminService, tokens application.TokenIssuer, docs []byte, cors string) *API {
	return &API{auth: auth, events: events, sales: sales, payouts: payouts, dash: dash, admin: admin, tokens: tokens, docs: docs, cors: cors}
}

func (a *API) Router() *gin.Engine {
	engine := gin.New()
	engine.RedirectTrailingSlash = false
	engine.Use(gin.Logger(), gin.Recovery(), a.corsMiddleware)
	engine.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	engine.GET("/api/docs/openapi.yaml", func(c *gin.Context) {
		c.Data(200, "application/yaml", a.docs)
	})

	api := engine.Group("/api")
	api.Use(a.optionalAuth)
	api.POST("/auth/register", a.register)
	api.POST("/auth/login", a.login)
	api.GET("/events", a.listEvents)
	api.GET("/events/:id", a.getEvent)
	api.GET("/events/:id/ticket-types", a.listTicketTypes)

	authd := api.Group("")
	authd.Use(a.requireAuth)
	authd.GET("/auth/me", a.me)
	authd.PATCH("/auth/me", a.updateMe)
	authd.POST("/events", a.createEvent)
	authd.PATCH("/events/:id", a.updateEvent)
	authd.POST("/events/:id/publish", a.publishEvent)
	authd.POST("/events/:id/cancel", a.cancelEvent)
	authd.POST("/events/:id/ticket-types", a.createTicketType)
	authd.PATCH("/ticket-types/:id", a.updateTicketType)
	authd.GET("/events/:id/attendance", a.attendance)
	authd.POST("/bookings", a.createBooking)
	authd.GET("/bookings", a.listBookings)
	authd.GET("/bookings/:id", a.getBooking)
	authd.POST("/bookings/:id/payments", a.initiatePayment)
	authd.POST("/payments/:id/simulate", a.simulatePayment)
	authd.POST("/pos/sales", a.posSale)
	authd.GET("/pos/sales", a.posSales)
	authd.GET("/tickets", a.listTickets)
	authd.GET("/tickets/:id", a.getTicket)
	authd.GET("/tickets/:id/qr", a.ticketQR)
	authd.POST("/tickets/validate", a.validateTicket)
	authd.GET("/organizer/events", a.myEvents)
	authd.GET("/organizer/ledger", a.ledger)
	authd.GET("/organizer/balance", a.balance)
	authd.GET("/staff/events", a.assignedEvents)
	authd.GET("/organizer/payouts", a.myPayouts)
	authd.POST("/organizer/payouts", a.requestPayout)
	authd.GET("/organizer/payout-accounts", a.payoutAccounts)
	authd.POST("/organizer/payout-accounts", a.createPayoutAccount)
	authd.GET("/organizer/staff", a.listStaff)
	authd.POST("/organizer/staff", a.createStaff)
	authd.POST("/organizer/staff/:id/events", a.assignStaff)
	authd.GET("/dashboard", a.dashboard)
	authd.GET("/admin/organizers", a.listOrganizers)
	authd.GET("/admin/balances", a.adminBalances)
	authd.GET("/admin/ledger", a.adminLedger)
	authd.POST("/admin/organizers/:id/approve", a.approveOrganizer)
	authd.POST("/admin/organizers/:id/reject", a.rejectOrganizer)
	authd.GET("/admin/events", a.myEvents)
	authd.GET("/admin/payouts", a.myPayouts)
	authd.POST("/admin/payouts/:id/approve", a.approvePayout)
	authd.POST("/admin/payouts/:id/reject", a.rejectPayout)
	authd.GET("/admin/settings", a.getSettings)
	authd.PATCH("/admin/settings", a.updateSettings)
	return engine
}

// Handler serves the API and accepts the same path with or without a trailing slash.
func (a *API) Handler() http.Handler {
	engine := a.Router()
	ui := v5emb.New("EventBooking API", "/api/docs/openapi.yaml", "/swagger/")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/swagger" {
			http.Redirect(w, r, "/swagger/", http.StatusTemporaryRedirect)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/swagger/") {
			ui.ServeHTTP(w, r)
			return
		}
		if len(r.URL.Path) > 1 && strings.HasSuffix(r.URL.Path, "/") {
			clone := r.Clone(r.Context())
			clone.URL.Path = strings.TrimRight(r.URL.Path, "/")
			clone.URL.RawPath = ""
			engine.ServeHTTP(w, clone)
			return
		}
		engine.ServeHTTP(w, r)
	})
}

func (a *API) corsMiddleware(c *gin.Context) {
	origin := a.cors
	if origin == "" {
		origin = "*"
	}
	c.Header("Access-Control-Allow-Origin", origin)
	c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
	c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
	if c.Request.Method == http.MethodOptions {
		c.AbortWithStatus(204)
		return
	}
	c.Next()
}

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

type eventBody struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Venue       string `json:"venue"`
	StartsAt    string `json:"starts_at"`
	EndsAt      string `json:"ends_at"`
	ImageURL    string `json:"image_url"`
}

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

func (a *API) publishEvent(c *gin.Context) {
	a.changeEvent(c, true)
}

func (a *API) cancelEvent(c *gin.Context) {
	a.changeEvent(c, false)
}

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

type ticketBody struct {
	Name           string `json:"name"`
	PriceCents     int64  `json:"price_cents"`
	TotalQuantity  int    `json:"total_quantity"`
	SaleStartsAt   string `json:"sale_starts_at"`
	SaleEndsAt     string `json:"sale_ends_at"`
	MaxPerPurchase int    `json:"max_per_purchase"`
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
func (a *API) rejectPayout(c *gin.Context)  { a.decidePayout(c, false) }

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
func (a *API) rejectOrganizer(c *gin.Context)  { a.reviewOrganizer(c, false) }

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
