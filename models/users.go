package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Location struct {
	Type        string    `bson:"type" json:"type"`
	Coordinates []float64 `bson:"coordinates" json:"coordinates"`
}

type User struct {
	ID       primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email    string             `bson:"email" json:"email"`
	Password string             `bson:"password,omitempty" json:"-"` // 🔐 hide in response

	// 👤 Basic Info
	FullName   string `bson:"full_name" json:"full_name"`
	Username   string `bson:"username" json:"username"`
	ProfilePic string `bson:"profile_pic" json:"profile_pic"`

	// 🌐 Socials
	InstaID  string `bson:"insta_id" json:"insta_id"`
	LinkedIn string `bson:"linkedin" json:"linkedin"`

	// 🎯 App-specific
	Interests  []string `bson:"interests" json:"interests"`
	IsHost     bool     `bson:"is_host" json:"is_host"`
	IsVerified bool     `bson:"is_verified" json:"is_verified"`

	// 📍 Location
	Location Location `bson:"location" json:"location"`
}
