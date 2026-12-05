package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/salhe123/EventBooking/application"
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
	authd.POST("/bookings/:id/refund", a.refundBooking)
	authd.GET("/notices", a.listNotices)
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
