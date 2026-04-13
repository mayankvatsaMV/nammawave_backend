package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Location struct {
	Type        string    `bson:"type" json:"type"`
	Coordinates []float64 `bson:"coordinates" json:"coordinates"`
}

type User struct {
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id"`

	Email    string `bson:"email" json:"email"`
	Password string `bson:"password" json:"password"`

	FullName  string   `bson:"full_name" json:"full_name"`
	Interests []string `bson:"interests" json:"interests"`
	IsHost    bool     `bson:"is_host" json:"is_host"`

	Location Location `bson:"location" json:"location"`

	// 🔥 OTP / Verification related
	IsVerified bool `bson:"is_verified" json:"is_verified"`
}
