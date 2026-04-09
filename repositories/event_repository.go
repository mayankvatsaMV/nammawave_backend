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

func getEventCollection() *mongo.Collection {
	return config.GetCollection("events")
}

func CreateEvent(event models.Event) (models.Event, error) {
	col := getEventCollection()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := col.InsertOne(ctx, event)
	if err != nil {
		return event, err
	}

	event.ID = res.InsertedID.(primitive.ObjectID)
	return event, nil
}

func GetEventByID(ctx context.Context, eventID string) (models.Event, error) {
	col := getEventCollection()

	objID, err := primitive.ObjectIDFromHex(eventID)
	if err != nil {
		return models.Event{}, err
	}

	var event models.Event
	err = col.FindOne(ctx, bson.M{"_id": objID}).Decode(&event)
	return event, err
}

func GetAllEvents(ctx context.Context) ([]models.Event, error) {
	col := getEventCollection()

	cursor, err := col.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var events []models.Event
	if err := cursor.All(ctx, &events); err != nil {
		return nil, err
	}

	return events, nil
}

func AddAttendee(ctx context.Context, eventID string, userID primitive.ObjectID) error {
	col := getEventCollection()

	objID, err := primitive.ObjectIDFromHex(eventID)
	if err != nil {
		return err
	}

	_, err = col.UpdateOne(ctx,
		bson.M{"_id": objID},
		bson.M{
			"$addToSet": bson.M{"attendees": userID},
			"$inc":      bson.M{"total_people": 1},
		},
	)
	return err
}

func RemoveAttendee(ctx context.Context, eventID string, userID primitive.ObjectID) error {
	col := getEventCollection()

	objID, err := primitive.ObjectIDFromHex(eventID)
	if err != nil {
		return err
	}

	_, err = col.UpdateOne(ctx,
		bson.M{"_id": objID},
		bson.M{
			"$pull": bson.M{"attendees": userID},
			"$inc":  bson.M{"total_people": -1},
		},
	)
	return err
}

func GetNearbyEvents(ctx context.Context, lng, lat float64, maxDistanceMeters float64) ([]models.Event, error) {
	col := getEventCollection()

	filter := bson.M{
		"location": bson.M{
			"$near": bson.M{
				"$geometry": bson.M{
					"type":        "Point",
					"coordinates": []float64{lng, lat},
				},
				"$maxDistance": maxDistanceMeters,
			},
		},
	}

	cursor, err := col.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var events []models.Event
	if err := cursor.All(ctx, &events); err != nil {
		return nil, err
	}

	return events, nil
}
