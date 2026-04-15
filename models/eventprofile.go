package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type EventProfile struct {
	ID     primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID primitive.ObjectID `bson:"user_id" json:"user_id"`

	// 🔥 Stats
	NammaPoints int     `bson:"namma_points" json:"namma_points"`
	Attended    int     `bson:"attended" json:"attended"`
	Hosted      int     `bson:"hosted" json:"hosted"`
	Tonight     int     `bson:"tonight" json:"tonight"` // events today
	Rating      float64 `bson:"rating" json:"rating"`

	// 🏅 Badges
	MyBadges []string `bson:"my_badges,omitempty" json:"my_badges"`

	// 🕒 Metadata
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}
