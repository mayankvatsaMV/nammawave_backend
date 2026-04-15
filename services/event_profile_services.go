package services

import (
	"context"
	"errors"
	"nammawave-backend/models"
	"nammawave-backend/repositories"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// ================= HELPER =================

func toObjectID(id string) primitive.ObjectID {
	objID, _ := primitive.ObjectIDFromHex(id)
	return objID
}

// ================= CREATE =================

func CreateEventProfile(ctx context.Context, userID string) (models.EventProfile, error) {

	// check if already exists
	_, err := repositories.GetEventProfileByUserID(ctx, userID)
	if err == nil {
		return models.EventProfile{}, errors.New("event profile already exists")
	}

	if err != mongo.ErrNoDocuments {
		return models.EventProfile{}, err
	}

	profile := models.EventProfile{
		UserID:      toObjectID(userID),
		NammaPoints: 0,
		Attended:    0,
		Hosted:      0,
		Tonight:     0,
		Rating:      0,
		MyBadges:    []string{},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return repositories.CreateEventProfile(profile)
}

// ================= GET =================

func GetEventProfile(ctx context.Context, userID string) (models.EventProfile, error) {
	profile, err := repositories.GetEventProfileByUserID(ctx, userID)
	if err != nil {
		return models.EventProfile{}, errors.New("event profile not found")
	}
	return profile, nil
}

// ================= UPDATE (GENERIC) =================

func UpdateEventProfile(userID string, update bson.M) error {

	update["updated_at"] = time.Now()

	return repositories.UpdateEventProfile(userID, update)
}

// ================= JOIN EVENT =================

func OnUserJoinedEvent(userID string) error {

	return repositories.IncrementEventProfileStats(userID, bson.M{
		"attended":     1,
		"namma_points": 10,
	})
}

// ================= HOST EVENT =================

func OnUserHostedEvent(userID string) error {

	return repositories.IncrementEventProfileStats(userID, bson.M{
		"hosted":       1,
		"namma_points": 50,
	})
}

// ================= TONIGHT EVENT =================

func IncrementTonight(userID string) error {

	return repositories.IncrementEventProfileStats(userID, bson.M{
		"tonight": 1,
	})
}

// ================= RATING =================

func UpdateUserRating(userID string, rating float64) error {

	update := bson.M{
		"rating":     rating,
		"updated_at": time.Now(),
	}

	return repositories.UpdateEventProfile(userID, update)
}

// ================= BADGES =================

func AddUserBadge(userID string, badge string) error {
	return repositories.AddBadge(userID, badge)
}

func RemoveUserBadge(userID string, badge string) error {
	return repositories.RemoveBadge(userID, badge)
}
