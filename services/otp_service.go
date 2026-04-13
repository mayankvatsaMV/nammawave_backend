package services

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"nammawave-backend/models"
	"nammawave-backend/repositories"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	otpExpiryMinutes = 2
	maxAttempts      = 5
)

// 🔢 Generate OTP
func generateOTP() string {
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}

// 📤 Send OTP
func SendOTP(ctx context.Context, identifier string) error {

	// check if OTP already exists
	_, err := repositories.GetOTPByIdentifier(ctx, identifier)

	var otpCode string

	if err == nil {
		// OTP exists → update (resend case)
		otpCode = generateOTP()

		update := bson.M{
			"code":       otpCode,
			"expires_at": time.Now().Add(otpExpiryMinutes * time.Minute),
			"attempts":   0,
		}

		err = repositories.UpdateOTP(ctx, identifier, update)
		if err != nil {
			return err
		}

	} else if err == mongo.ErrNoDocuments {

		// create new OTP
		otpCode = generateOTP()

		otp := models.OTP{
			Identifier: identifier,
			Code:       otpCode,
			ExpiresAt:  time.Now().Add(otpExpiryMinutes * time.Minute),
			Attempts:   0,
			CreatedAt:  time.Now(),
		}

		_, err = repositories.CreateOTP(ctx, otp)
		if err != nil {
			return err
		}

	} else {
		return err
	}

	// 🔥 CALL EMAIL FUNCTION HERE
	err = SendEmailOTP(identifier, otpCode)
	if err != nil {
		return err
	}

	fmt.Println("OTP sent to:", identifier)

	return nil
}

// ✅ Verify OTP
func VerifyOTP(ctx context.Context, identifier, inputCode string) error {

	otp, err := repositories.GetOTPByIdentifier(ctx, identifier)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return errors.New("otp expired or not found")
		}
		return err
	}

	// check attempts
	if otp.Attempts >= maxAttempts {
		return errors.New("max attempts exceeded")
	}

	// wrong OTP
	if otp.Code != inputCode {
		_ = repositories.IncrementOTPAttempts(ctx, identifier)
		return errors.New("invalid otp")
	}

	// success → delete OTP
	err = repositories.DeleteOTP(ctx, identifier)
	if err != nil {
		return err
	}

	// update user as verified
	err = repositories.UpdateUserProfileByIdentifier(ctx, identifier, bson.M{
		"is_verified": true,
	})
	if err != nil {
		return err
	}

	return nil
}
