package repositories

import (
	"context"
	"nammawave-backend/config"
	"nammawave-backend/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// ✅ Create OTP
func CreateOTP(ctx context.Context, otp models.OTP) (models.OTP, error) {
	col := config.GetCollection("otps")

	res, err := col.InsertOne(ctx, otp)
	if err != nil {
		return otp, err
	}

	// optional: set ID if needed
	if id, ok := res.InsertedID.(interface{}); ok {
		_ = id
	}

	return otp, nil
}

// ✅ Get OTP (only if NOT expired)
func GetOTPByIdentifier(ctx context.Context, identifier string) (models.OTP, error) {
	col := config.GetCollection("otps")

	var otp models.OTP

	err := col.FindOne(ctx, bson.M{
		"identifier": identifier,
		"expires_at": bson.M{
			"$gt": time.Now(),
		},
	}).Decode(&otp)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return otp, err
		}
		return otp, err
	}

	return otp, nil
}

// ✅ Delete OTP (after success)
func DeleteOTP(ctx context.Context, identifier string) error {
	col := config.GetCollection("otps")

	_, err := col.DeleteOne(ctx, bson.M{
		"identifier": identifier,
	})

	return err
}

// ✅ Increment Attempts
func IncrementOTPAttempts(ctx context.Context, identifier string) error {
	col := config.GetCollection("otps")

	_, err := col.UpdateOne(
		ctx,
		bson.M{
			"identifier": identifier,
			"expires_at": bson.M{"$gt": time.Now()}, // 🔥 only valid OTP
		},
		bson.M{
			"$inc": bson.M{"attempts": 1},
		},
	)

	return err
}

// ✅ Update OTP (resend case)
func UpdateOTP(ctx context.Context, identifier string, update bson.M) error {
	col := config.GetCollection("otps")

	_, err := col.UpdateOne(
		ctx,
		bson.M{
			"identifier": identifier,
		},
		bson.M{
			"$set": update,
		},
	)

	return err
}

// ✅ Optional: Get OTP including expired (debug/admin)
func GetOTPAny(ctx context.Context, identifier string) (models.OTP, error) {
	col := config.GetCollection("otps")

	var otp models.OTP

	err := col.FindOne(ctx, bson.M{
		"identifier": identifier,
	}).Decode(&otp)

	return otp, err
}
func UpdateUserProfileByIdentifier(ctx context.Context, identifier string, update bson.M) error {
	col := config.GetCollection("users")

	_, err := col.UpdateOne(
		ctx,
		bson.M{"email": identifier}, // identifier = email
		bson.M{"$set": update},
	)

	return err
}
