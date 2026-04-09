package services

import (
	"context"
	"errors"
	"nammawave-backend/models"
	"nammawave-backend/repositories"
	"nammawave-backend/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func Signup(ctx context.Context, email, password string) (models.User, error) {
	_, err := repositories.GetUserByEmail(ctx, email)

	if err == nil {
		return models.User{}, errors.New("user already exists")
	}

	if err != mongo.ErrNoDocuments {
		return models.User{}, err // DB error
	}

	hash, err := utils.HashPassword(password)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{
		Email:    email,
		Password: hash,
	}

	return repositories.CreateUser(user)
}
func Login(ctx context.Context, email, password string) (map[string]interface{}, error) {
	user, err := repositories.GetUserByEmail(ctx, email)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	if err := utils.CheckPassword(password, user.Password); err != nil {
		return nil, errors.New("invalid credentials")
	}

	at, aexp, err := utils.GenerateAccessToken(user.ID.Hex())
	if err != nil {
		return nil, err
	}

	rt, rexp, err := utils.GenerateRefreshToken(user.ID.Hex())
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"access_token":  at,
		"refresh_token": rt,
		"access_exp":    aexp,
		"refresh_exp":   rexp,
	}, nil
}

func UpdateProfile(userID string, fullName string, interests []string, isHost bool, lat, long float64) error {

	update := bson.M{
		"full_name": fullName,
		"interests": interests,
		"is_host":   isHost,
		"location": bson.M{
			"type":        "Point",
			"coordinates": []float64{long, lat},
		},
	}

	return repositories.UpdateUserProfile(userID, update)
}

func GetProfile(ctx context.Context, userID string) (models.User, error) {
	user, err := repositories.GetUserByID(ctx, userID)
	if err != nil {
		return models.User{}, errors.New("user not found")
	}

	user.Password = "" // never expose password
	return user, nil
}
