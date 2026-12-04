package http

import (
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/salhe123/EventBooking/domain"
	"github.com/salhe123/EventBooking/shared"
)

func writeError(c *gin.Context, err error) {
	var de *domain.Error
	msg := "unexpected error"
	if errors.As(err, &de) && de.Msg != "" {
		msg = de.Msg
	}
	switch {
	case errors.Is(err, domain.ErrNotFound):
		fail(c, 404, "not_found", msg)
	case errors.Is(err, domain.ErrUnauthorized):
		fail(c, 401, "unauthorized", msg)
	case errors.Is(err, domain.ErrForbidden):
		fail(c, 403, "forbidden", msg)
	case errors.Is(err, domain.ErrSoldOut):
		fail(c, 409, "sold_out", msg)
	case errors.Is(err, domain.ErrInsufficientBalance):
		fail(c, 409, "insufficient_balance", msg)
	case errors.Is(err, domain.ErrConflict):
		fail(c, 409, "conflict", msg)
	case errors.Is(err, domain.ErrValidation):
		fail(c, 400, "validation", msg)
	default:
		log.Printf("internal error: %v", err)
		fail(c, 500, "internal", "unexpected error")
	}
}

func fail(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}

func pageQuery(c *gin.Context) shared.Page {
	number, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	return shared.NewPage(number, size)
}

func writePage(c *gin.Context, page shared.Page, total int, data any) {
	c.JSON(200, gin.H{"data": data, "page": page.Number, "page_size": page.Size, "total": total})
}

func bindOptional(c *gin.Context, dest any) bool {
	if c.Request.ContentLength == 0 {
		return true
	}
	if err := c.ShouldBindJSON(dest); err != nil {
		fail(c, 400, "validation", "request body must be JSON")
		return false
	}
	return true
}

func parseTimeQuery(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, domain.E(domain.ErrValidation, "dates must use RFC3339, for example 2026-12-07T08:00:00Z")
	}
	return &parsed, nil
}
