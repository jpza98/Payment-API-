package handlers

import (
	"context"
	"strconv"
	"time"

	"payment-api/internal/repository"
	"payment-api/internal/response"
	"payment-api/models"
	"payment-api/ws"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func simulateGateway() (string, string) {
	return "gw_" + primitive.NewObjectID().Hex(), models.StatusCompleted
}

func CreatePayment(c *gin.Context) {
	var req models.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	existing, err := repository.FindByKey(ctx, req.IdempotencyKey)
	if err != nil {
		response.Internal(c)
		return
	}
	if existing != nil {
		response.OK(c, existing)
		return
	}

	gatewayID, gatewayStatus := simulateGateway()
	now := time.Now()
	payment := &models.Payment{
		ID:             primitive.NewObjectID(),
		IdempotencyKey: req.IdempotencyKey,
		UserID:         req.UserID,
		Amount:         req.Amount,
		Currency:       req.Currency,
		Description:    req.Description,
		Status:         gatewayStatus,
		Method:         req.Method,
		GatewayID:      gatewayID,
		Metadata:       req.Metadata,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := repository.Insert(ctx, payment); err != nil {
		response.Internal(c)
		return
	}
	ws.BroadcastPayment(payment.UserID, *payment)
	response.Created(c, payment)
}

func ListPayments(c *gin.Context) {
	filter := bson.M{}
	if q := c.Query("user_id"); q != "" {
		filter["user_id"] = q
	}
	if q := c.Query("status"); q != "" {
		filter["status"] = q
	}
	limit := 0
	if l := c.Query("limit"); l != "" {
		if n, _ := strconv.Atoi(l); n > 0 {
			limit = n
		}
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	list, err := repository.List(ctx, filter, limit)
	if err != nil {
		response.Internal(c)
		return
	}
	response.OK(c, list)
}

func GetPayment(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.BadRequest(c)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	payment, err := repository.FindByID(ctx, id)
	if err != nil {
		response.Internal(c)
		return
	}
	if payment == nil {
		response.NotFound(c)
		return
	}
	response.OK(c, payment)
}

func UpdateStatus(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.BadRequest(c)
		return
	}
	var req models.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	updated, err := repository.UpdateStatus(ctx, id, req.Status)
	if err != nil {
		response.Internal(c)
		return
	}
	if updated == nil {
		response.NotFound(c)
		return
	}
	ws.BroadcastPayment(updated.UserID, *updated)
	response.OK(c, updated)
}

func Refund(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.BadRequest(c)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	payment, err := repository.FindByID(ctx, id)
	if err != nil {
		response.Internal(c)
		return
	}
	if payment == nil {
		response.NotFound(c)
		return
	}
	if payment.Status != models.StatusCompleted {
		response.BadRequest(c)
		return
	}
	updated, err := repository.SetRefunded(ctx, id)
	if err != nil {
		response.Internal(c)
		return
	}
	ws.BroadcastPayment(updated.UserID, *updated)
	response.OK(c, updated)
}

func Webhook(c *gin.Context) {
	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.BadRequest(c)
		return
	}
	response.OK(c, gin.H{"received": true})
}
