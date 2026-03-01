package handlers

import (
	"context"
	"net/http"
	"time"

	"payment-api/config"
	"payment-api/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

const paymentsColl = "payments"

func simulateGateway() (gatewayID string, status string) {
	return "gw_" + primitive.NewObjectID().Hex(), models.StatusCompleted
}

func CreatePayment(c *gin.Context) {
	var req models.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	col := config.DB.Collection(paymentsColl)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	var existing models.Payment
	err := col.FindOne(ctx, bson.M{"idempotency_key": req.IdempotencyKey}).Decode(&existing)
	if err == nil {
		c.JSON(http.StatusOK, existing)
		return
	}
	if err != mongo.ErrNoDocuments {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	gatewayID, gatewayStatus := simulateGateway()
	now := time.Now()
	payment := models.Payment{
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
	if _, err := col.InsertOne(ctx, payment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create payment"})
		return
	}
	c.JSON(http.StatusCreated, payment)
}

func ListPayments(c *gin.Context) {
	filter := bson.M{}
	if q := c.Query("user_id"); q != "" {
		filter["user_id"] = q
	}
	if q := c.Query("status"); q != "" {
		filter["status"] = q
	}
	col := config.DB.Collection(paymentsColl)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	cur, err := col.Find(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list payments"})
		return
	}
	defer cur.Close(ctx)
	var payments []models.Payment
	if err := cur.All(ctx, &payments); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode payments"})
		return
	}
	if payments == nil {
		payments = []models.Payment{}
	}
	c.JSON(http.StatusOK, payments)
}

func GetPayment(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payment id"})
		return
	}
	col := config.DB.Collection(paymentsColl)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	var payment models.Payment
	if err := col.FindOne(ctx, bson.M{"_id": id}).Decode(&payment); err != nil {
		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusNotFound, gin.H{"error": "payment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	c.JSON(http.StatusOK, payment)
}

func UpdateStatus(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payment id"})
		return
	}
	var req models.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	col := config.DB.Collection(paymentsColl)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	result, err := col.UpdateOne(ctx, bson.M{"_id": id},
		bson.M{"$set": bson.M{"status": req.Status, "updated_at": time.Now()}})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update status"})
		return
	}
	if result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "payment not found"})
		return
	}
	var updated models.Payment
	_ = col.FindOne(ctx, bson.M{"_id": id}).Decode(&updated)
	c.JSON(http.StatusOK, updated)
}

func Refund(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payment id"})
		return
	}
	col := config.DB.Collection(paymentsColl)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	var payment models.Payment
	if err := col.FindOne(ctx, bson.M{"_id": id}).Decode(&payment); err != nil {
		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusNotFound, gin.H{"error": "payment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	if payment.Status != models.StatusCompleted {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only completed payments can be refunded"})
		return
	}
	if _, err := col.UpdateOne(ctx, bson.M{"_id": id},
		bson.M{"$set": bson.M{"status": models.StatusRefunded, "updated_at": time.Now()}}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to refund"})
		return
	}
	payment.Status = models.StatusRefunded
	payment.UpdatedAt = time.Now()
	c.JSON(http.StatusOK, payment)
}

func Webhook(c *gin.Context) {
	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"received": true})
}
