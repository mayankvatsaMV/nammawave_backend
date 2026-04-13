package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OTP struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Identifier string             `bson:"identifier" json:"identifier"`
	// this will be email (same as User.Email)
	Code      string    `bson:"code" json:"-"` // never expose
	ExpiresAt time.Time `bson:"expires_at" json:"expires_at"`

	Attempts int `bson:"attempts" json:"attempts"`

	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}
