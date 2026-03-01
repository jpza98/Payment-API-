package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	ErrBadRequest   = "bad_request"
	ErrUnauthorized = "unauthorized"
	ErrNotFound     = "not_found"
	ErrInternal     = "internal_error"
	ErrTooMany      = "too_many_requests"
)

func BadRequest(c *gin.Context) {
	c.JSON(http.StatusBadRequest, gin.H{"error": ErrBadRequest})
	c.Abort()
}

func Unauthorized(c *gin.Context) {
	c.JSON(http.StatusUnauthorized, gin.H{"error": ErrUnauthorized})
	c.Abort()
}

func NotFound(c *gin.Context) {
	c.JSON(http.StatusNotFound, gin.H{"error": ErrNotFound})
	c.Abort()
}

func TooManyRequests(c *gin.Context) {
	c.JSON(http.StatusTooManyRequests, gin.H{"error": ErrTooMany})
	c.Abort()
}

func Internal(c *gin.Context) {
	c.JSON(http.StatusInternalServerError, gin.H{"error": ErrInternal})
	c.Abort()
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, data)
}

func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, data)
}
