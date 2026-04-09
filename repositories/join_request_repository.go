package repositories

import (
	"context"
	"nammawave-backend/config"
	"nammawave-backend/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func getJoinRequestCollection() *mongo.Collection {
	return config.GetCollection("join_requests")
}

// CreateJoinRequest inserts a new join request
func CreateJoinRequest(ctx context.Context, req models.JoinRequest) (models.JoinRequest, error) {
	col := getJoinRequestCollection()

	c, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	res, err := col.InsertOne(c, req)
	if err != nil {
		return req, err
	}

	req.ID = res.InsertedID.(primitive.ObjectID)
	return req, nil
}

// GetJoinRequest finds an existing join request by event + user
func GetJoinRequest(ctx context.Context, eventID, userID primitive.ObjectID) (models.JoinRequest, error) {
	col := getJoinRequestCollection()

	var req models.JoinRequest
	err := col.FindOne(ctx, bson.M{
		"event_id": eventID,
		"user_id":  userID,
	}).Decode(&req)

	return req, err
}

// GetPendingRequestsByEvent returns all pending join requests for an event
func GetPendingRequestsByEvent(ctx context.Context, eventID primitive.ObjectID) ([]models.JoinRequest, error) {
	col := getJoinRequestCollection()

	cursor, err := col.Find(ctx, bson.M{
		"event_id": eventID,
		"status":   "pending",
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var requests []models.JoinRequest
	if err := cursor.All(ctx, &requests); err != nil {
		return nil, err
	}

	return requests, nil
}

// UpdateJoinRequestStatus updates the status of a join request
func UpdateJoinRequestStatus(ctx context.Context, requestID primitive.ObjectID, status string) error {
	col := getJoinRequestCollection()

	_, err := col.UpdateOne(ctx,
		bson.M{"_id": requestID},
		bson.M{
			"$set": bson.M{
				"status":     status,
				"updated_at": time.Now(),
			},
		},
	)
	return err
}

// GetJoinRequestByID returns a join request by its ID
func GetJoinRequestByID(ctx context.Context, requestID primitive.ObjectID) (models.JoinRequest, error) {
	col := getJoinRequestCollection()

	var req models.JoinRequest
	err := col.FindOne(ctx, bson.M{"_id": requestID}).Decode(&req)
	return req, err
}
