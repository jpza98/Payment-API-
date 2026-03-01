package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	StatusPending   = "pending"
	StatusCompleted = "completed"
	StatusFailed    = "failed"
	StatusRefunded  = "refunded"
)

const (
	MethodPix        = "pix"
	MethodCreditCard = "credit_card"
	MethodBoleto     = "boleto"
)

type Payment struct {
	ID             primitive.ObjectID  `json:"id" bson:"_id,omitempty"`
	IdempotencyKey string              `json:"idempotency_key" bson:"idempotency_key"`
	UserID         string              `json:"user_id" bson:"user_id"`
	Amount         float64             `json:"amount" bson:"amount"`
	Currency       string              `json:"currency" bson:"currency"`
	Description    string              `json:"description" bson:"description"`
	Status         string              `json:"status" bson:"status"`
	Method         string              `json:"method" bson:"method"`
	GatewayID      string              `json:"gateway_id,omitempty" bson:"gateway_id,omitempty"`
	Metadata       map[string]string   `json:"metadata,omitempty" bson:"metadata,omitempty"`
	PaidAt         *time.Time          `json:"paid_at,omitempty" bson:"paid_at,omitempty"`
	CreatedAt      time.Time           `json:"created_at" bson:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at" bson:"updated_at"`
}

type CreatePaymentRequest struct {
	IdempotencyKey string            `json:"idempotency_key" binding:"required"`
	UserID         string            `json:"user_id" binding:"required"`
	Amount         float64           `json:"amount" binding:"required,gt=0"`
	Currency       string            `json:"currency" binding:"required"`
	Description    string            `json:"description" binding:"required"`
	Method         string            `json:"method" binding:"required,oneof=pix credit_card boleto"`
	Metadata       map[string]string `json:"metadata"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending completed failed refunded"`
}
