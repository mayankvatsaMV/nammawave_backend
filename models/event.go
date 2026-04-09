package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Event struct {
	ID          primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	Title       string               `bson:"title" json:"title"`
	Description string               `bson:"description" json:"description"`
	Category    string               `bson:"category" json:"category"` // vibe/theme e.g. "chill", "party", "tech"

	Location    Location             `bson:"location" json:"location"`
	LocationName string              `bson:"location_name" json:"location_name"` // human-readable address

	EventType   string               `bson:"event_type" json:"event_type"`   // "public" or "private"
	Visibility  string               `bson:"visibility" json:"visibility"`   // "visible" or "hidden" (only matters for private events)
	Verified    bool                 `bson:"verified" json:"verified"`

	HostID      primitive.ObjectID   `bson:"host_id" json:"host_id"`
	HostName    string               `bson:"host_name" json:"host_name"`
	CohostIDs   []primitive.ObjectID `bson:"cohost_ids,omitempty" json:"cohost_ids"`
	CohostNames []string             `bson:"cohost_names,omitempty" json:"cohost_names"`

	StartTime   time.Time            `bson:"start_time" json:"start_time"`
	EndTime     time.Time            `bson:"end_time" json:"end_time"`

	IsFree      bool                 `bson:"is_free" json:"is_free"`
	Price       float64              `bson:"price,omitempty" json:"price,omitempty"` // only if paid

	Highlights  []string             `bson:"highlights,omitempty" json:"highlights"` // USP / hot points

	Attendees      []primitive.ObjectID `bson:"attendees,omitempty" json:"attendees"`
	PendingRequests []primitive.ObjectID `bson:"pending_requests,omitempty" json:"pending_requests"` // user IDs with pending join requests
	TotalPeople    int                  `bson:"total_people" json:"total_people"`

	CreatedAt   time.Time            `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time            `bson:"updated_at" json:"updated_at"`
}

// JoinRequest represents a request to join a private event
type JoinRequest struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	EventID   primitive.ObjectID `bson:"event_id" json:"event_id"`
	UserID    primitive.ObjectID `bson:"user_id" json:"user_id"`
	UserName  string             `bson:"user_name" json:"user_name"`
	Status    string             `bson:"status" json:"status"` // "pending", "approved", "rejected"
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}
