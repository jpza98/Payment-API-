package repository

import (
	"context"
	"time"

	"payment-api/config"
	"payment-api/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	defaultLimit = 50
	maxLimit     = 100
)

func FindByKey(ctx context.Context, key string) (*models.Payment, error) {
	var p models.Payment
	err := config.DB.Collection(config.PaymentsColl).FindOne(ctx, bson.M{"idempotency_key": key}).Decode(&p)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func Insert(ctx context.Context, p *models.Payment) error {
	_, err := config.DB.Collection(config.PaymentsColl).InsertOne(ctx, p)
	return err
}

func FindByID(ctx context.Context, id primitive.ObjectID) (*models.Payment, error) {
	var p models.Payment
	err := config.DB.Collection(config.PaymentsColl).FindOne(ctx, bson.M{"_id": id}).Decode(&p)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func List(ctx context.Context, filter bson.M, limit int) ([]models.Payment, error) {
	if limit <= 0 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	opts := options.Find().SetLimit(int64(limit)).SetSort(bson.D{{Key: "created_at", Value: -1}})
	cur, err := config.DB.Collection(config.PaymentsColl).Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []models.Payment
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []models.Payment{}
	}
	return out, nil
}

func UpdateStatus(ctx context.Context, id primitive.ObjectID, status string) (*models.Payment, error) {
	res, err := config.DB.Collection(config.PaymentsColl).UpdateOne(ctx, bson.M{"_id": id},
		bson.M{"$set": bson.M{"status": status, "updated_at": time.Now()}})
	if err != nil || res.MatchedCount == 0 {
		return nil, err
	}
	return FindByID(ctx, id)
}

func SetRefunded(ctx context.Context, id primitive.ObjectID) (*models.Payment, error) {
	return UpdateStatus(ctx, id, models.StatusRefunded)
}
