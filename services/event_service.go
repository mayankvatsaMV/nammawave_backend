package services

import (
	"context"
	"errors"
	"nammawave-backend/models"
	"nammawave-backend/repositories"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func CreateEvent(ctx context.Context, event models.Event, hostID string) (models.Event, error) {
	objID, err := primitive.ObjectIDFromHex(hostID)
	if err != nil {
		return models.Event{}, errors.New("invalid host ID")
	}

	// fetch host name from DB
	host, err := repositories.GetUserByID(ctx, hostID)
	if err != nil {
		return models.Event{}, errors.New("host user not found")
	}

	event.HostID = objID
	event.HostName = host.FullName
	event.Attendees = []primitive.ObjectID{objID} // host is the first attendee
	event.TotalPeople = 1
	event.CreatedAt = time.Now()
	event.UpdatedAt = time.Now()

	// if free, price should be 0
	if event.IsFree {
		event.Price = 0
	}

	// default visibility for private events
	if event.EventType == "private" && event.Visibility == "" {
		event.Visibility = "visible"
	}
	if event.EventType == "public" {
		event.Visibility = "visible" // public events are always visible
	}

	return repositories.CreateEvent(event)
}

func GetEvent(ctx context.Context, eventID string) (models.Event, error) {
	event, err := repositories.GetEventByID(ctx, eventID)
	if err != nil {
		return models.Event{}, errors.New("event not found")
	}
	return event, nil
}

func GetAllEvents(ctx context.Context) ([]models.Event, error) {
	return repositories.GetAllEvents(ctx)
}

// JoinEvent handles the join flow:
//   - Public event → direct join
//   - Private + visible event → returns error telling the user to send a join request
//   - Private + hidden event → returns "event not found" (shouldn't be discoverable)
func JoinEvent(ctx context.Context, eventID string, userID string) error {
	event, err := repositories.GetEventByID(ctx, eventID)
	if err != nil {
		return errors.New("event not found")
	}

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return errors.New("invalid user ID")
	}

	// check if already joined
	for _, a := range event.Attendees {
		if a == objID {
			return errors.New("already joined this event")
		}
	}

	// Private event — cannot join directly
	if event.EventType == "private" {
		if event.Visibility == "hidden" {
			return errors.New("event not found")
		}
		// visible private event — user should send a join request instead
		return errors.New("this is a private event, please send a join request instead")
	}

	// Public event — direct join
	return repositories.AddAttendee(ctx, eventID, objID)
}

// RequestToJoinEvent creates a pending join request for a private visible event
func RequestToJoinEvent(ctx context.Context, eventID string, userID string) (models.JoinRequest, error) {
	event, err := repositories.GetEventByID(ctx, eventID)
	if err != nil {
		return models.JoinRequest{}, errors.New("event not found")
	}

	// only private + visible events accept join requests
	if event.EventType != "private" {
		return models.JoinRequest{}, errors.New("this is a public event, you can join directly")
	}
	if event.Visibility == "hidden" {
		return models.JoinRequest{}, errors.New("event not found")
	}

	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return models.JoinRequest{}, errors.New("invalid user ID")
	}

	// check if already an attendee
	for _, a := range event.Attendees {
		if a == userObjID {
			return models.JoinRequest{}, errors.New("you are already a member of this event")
		}
	}

	// check if a pending request already exists
	eventObjID, _ := primitive.ObjectIDFromHex(eventID)
	existing, err := repositories.GetJoinRequest(ctx, eventObjID, userObjID)
	if err == nil {
		if existing.Status == "pending" {
			return models.JoinRequest{}, errors.New("you already have a pending join request for this event")
		}
		if existing.Status == "rejected" {
			return models.JoinRequest{}, errors.New("your join request was rejected by the host")
		}
	}

	// fetch user name
	user, err := repositories.GetUserByID(ctx, userID)
	if err != nil {
		return models.JoinRequest{}, errors.New("user not found")
	}

	joinReq := models.JoinRequest{
		EventID:   eventObjID,
		UserID:    userObjID,
		UserName:  user.FullName,
		Status:    "pending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return repositories.CreateJoinRequest(ctx, joinReq)
}

// GetPendingRequests returns all pending join requests for an event (only the host can view)
func GetPendingRequests(ctx context.Context, eventID string, hostUserID string) ([]models.JoinRequest, error) {
	event, err := repositories.GetEventByID(ctx, eventID)
	if err != nil {
		return nil, errors.New("event not found")
	}

	hostObjID, err := primitive.ObjectIDFromHex(hostUserID)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	// only the host can view pending requests
	if event.HostID != hostObjID {
		return nil, errors.New("only the host can view join requests")
	}

	eventObjID, _ := primitive.ObjectIDFromHex(eventID)
	return repositories.GetPendingRequestsByEvent(ctx, eventObjID)
}

// ApproveJoinRequest approves a pending request and adds the user as an attendee
func ApproveJoinRequest(ctx context.Context, requestID string, hostUserID string) error {
	reqObjID, err := primitive.ObjectIDFromHex(requestID)
	if err != nil {
		return errors.New("invalid request ID")
	}

	joinReq, err := repositories.GetJoinRequestByID(ctx, reqObjID)
	if err != nil {
		return errors.New("join request not found")
	}

	if joinReq.Status != "pending" {
		return errors.New("this request has already been " + joinReq.Status)
	}

	// verify the caller is the host
	event, err := repositories.GetEventByID(ctx, joinReq.EventID.Hex())
	if err != nil {
		return errors.New("event not found")
	}

	hostObjID, err := primitive.ObjectIDFromHex(hostUserID)
	if err != nil {
		return errors.New("invalid user ID")
	}

	if event.HostID != hostObjID {
		return errors.New("only the host can approve join requests")
	}

	// update request status
	if err := repositories.UpdateJoinRequestStatus(ctx, reqObjID, "approved"); err != nil {
		return errors.New("failed to approve request")
	}

	// add user as attendee
	return repositories.AddAttendee(ctx, joinReq.EventID.Hex(), joinReq.UserID)
}

// RejectJoinRequest rejects a pending request
func RejectJoinRequest(ctx context.Context, requestID string, hostUserID string) error {
	reqObjID, err := primitive.ObjectIDFromHex(requestID)
	if err != nil {
		return errors.New("invalid request ID")
	}

	joinReq, err := repositories.GetJoinRequestByID(ctx, reqObjID)
	if err != nil {
		return errors.New("join request not found")
	}

	if joinReq.Status != "pending" {
		return errors.New("this request has already been " + joinReq.Status)
	}

	// verify the caller is the host
	event, err := repositories.GetEventByID(ctx, joinReq.EventID.Hex())
	if err != nil {
		return errors.New("event not found")
	}

	hostObjID, err := primitive.ObjectIDFromHex(hostUserID)
	if err != nil {
		return errors.New("invalid user ID")
	}

	if event.HostID != hostObjID {
		return errors.New("only the host can reject join requests")
	}

	return repositories.UpdateJoinRequestStatus(ctx, reqObjID, "rejected")
}

func LeaveEvent(ctx context.Context, eventID string, userID string) error {
	event, err := repositories.GetEventByID(ctx, eventID)
	if err != nil {
		return errors.New("event not found")
	}

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return errors.New("invalid user ID")
	}

	// check if user is the host — host can't leave
	if event.HostID == objID {
		return errors.New("host cannot leave their own event")
	}

	return repositories.RemoveAttendee(ctx, eventID, objID)
}

func GetNearbyEvents(ctx context.Context, lng, lat, radiusKm float64) ([]models.Event, error) {
	maxDistMeters := radiusKm * 1000 // convert km to meters
	return repositories.GetNearbyEvents(ctx, lng, lat, maxDistMeters)
}
