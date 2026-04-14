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

func CreateUser(user models.User) (models.User, error) {
	col := config.GetCollection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 🔥 Ensure defaults
	if user.Interests == nil {
		user.Interests = []string{}
	}

	// Optional defaults
	if user.ProfilePic == "" {
		user.ProfilePic = ""
	}

	// Insert
	res, err := col.InsertOne(ctx, user)
	if err != nil {
		return user, err
	}

	user.ID = res.InsertedID.(primitive.ObjectID)

	return user, nil
}

func GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	col := config.GetCollection("users")

	var user models.User

	err := col.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return user, err // user not found
		}
		return user, err // other DB error
	}

	return user, nil
}
func GetUserByID(ctx context.Context, userID string) (models.User, error) {
	col := config.GetCollection("users")

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return models.User{}, err
	}

	var user models.User
	err = col.FindOne(ctx, bson.M{"_id": objID}).Decode(&user)
	return user, err
}

func UpdateUserProfile(userID string, update bson.M) error {
	col := config.GetCollection("users")

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = col.UpdateOne(
		ctx,
		bson.M{"_id": objID},
		bson.M{"$set": update},
	)

	return err
}
