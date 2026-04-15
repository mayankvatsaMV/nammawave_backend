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

func getEventProfileCollection() *mongo.Collection {
	return config.GetCollection("event_profiles")
}

// ================= CREATE =================

func CreateEventProfile(profile models.EventProfile) (models.EventProfile, error) {
	col := getEventProfileCollection()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := col.InsertOne(ctx, profile)
	if err != nil {
		return profile, err
	}

	profile.ID = res.InsertedID.(primitive.ObjectID)
	return profile, nil
}

// ================= GET =================

func GetEventProfileByUserID(ctx context.Context, userID string) (models.EventProfile, error) {
	col := getEventProfileCollection()

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return models.EventProfile{}, err
	}

	var profile models.EventProfile
	err = col.FindOne(ctx, bson.M{"user_id": objID}).Decode(&profile)
	return profile, err
}

// ================= UPDATE =================

func UpdateEventProfile(userID string, update bson.M) error {
	col := getEventProfileCollection()

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = col.UpdateOne(
		ctx,
		bson.M{"user_id": objID},
		bson.M{"$set": update},
	)

	return err
}

// ================= INCREMENT STATS =================

func IncrementEventProfileStats(userID string, update bson.M) error {
	col := getEventProfileCollection()

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = col.UpdateOne(
		ctx,
		bson.M{"user_id": objID},
		bson.M{"$inc": update},
	)

	return err
}

// ================= BADGES =================

func AddBadge(userID string, badge string) error {
	col := getEventProfileCollection()

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = col.UpdateOne(
		ctx,
		bson.M{"user_id": objID},
		bson.M{
			"$addToSet": bson.M{"my_badges": badge},
		},
	)

	return err
}

func RemoveBadge(userID string, badge string) error {
	col := getEventProfileCollection()

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = col.UpdateOne(
		ctx,
		bson.M{"user_id": objID},
		bson.M{
			"$pull": bson.M{"my_badges": badge},
		},
	)

	return err
}
