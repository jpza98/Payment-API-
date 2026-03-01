package handlers

import (
	"net/http"
	"os"
	"time"

	"payment-api/middleware"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type TokenRequest struct {
	UserID string `json:"user_id"`
}

type TokenResponse struct {
	Token     string `json:"token"`
	ExpiresIn int    `json:"expires_in_seconds"`
}

func IssueToken(c *gin.Context) {
	req := TokenRequest{UserID: c.Query("user_id")}
	if req.UserID == "" {
		_ = c.ShouldBindJSON(&req)
	}
	if req.UserID == "" {
		req.UserID = "user_dev"
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-in-production"
	}
	expiresIn := 24 * time.Hour
	claims := &middleware.Claims{
		Subject: req.UserID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to sign token"})
		return
	}
	c.JSON(http.StatusOK, TokenResponse{
		Token:     tokenString,
		ExpiresIn: int(expiresIn.Seconds()),
	})
}
