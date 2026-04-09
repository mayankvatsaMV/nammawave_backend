package controllers

import (
	"nammawave-backend/models"
	"nammawave-backend/services"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// CreateEventRequest represents event creation payload
type CreateEventRequest struct {
	Title        string   `json:"title" binding:"required" example:"Sunset Vibes"`
	Description  string   `json:"description" binding:"required" example:"Chill music at the lake"`
	Category     string   `json:"category" binding:"required" example:"chill"`
	LocationName string   `json:"location_name" example:"Ulsoor Lake, Bangalore"`
	Latitude     float64  `json:"latitude" example:"12.98"`
	Longitude    float64  `json:"longitude" example:"77.62"`
	EventType    string   `json:"event_type" binding:"required" example:"public"`
	Visibility   string   `json:"visibility" example:"visible"` // "visible" or "hidden" (for private events)
	CohostNames  []string `json:"cohost_names"`
	StartTime    string   `json:"start_time" binding:"required" example:"2026-04-10T18:00:00Z"`
	EndTime      string   `json:"end_time" binding:"required" example:"2026-04-10T21:00:00Z"`
	IsFree       bool     `json:"is_free" example:"true"`
	Price        float64  `json:"price" example:"0"`
	Highlights   []string `json:"highlights"`
}

// CreateEvent godoc
// @Summary Create a new event
// @Tags Events
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body CreateEventRequest true "Event data"
// @Success 201 {object} map[string]interface{} "Event created"
// @Failure 400 {object} map[string]string "Validation error"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Server error"
// @Router /events [post]
func CreateEvent(c *gin.Context) {
	userID := c.GetString("user_id")

	var body CreateEventRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	startTime, err := time.Parse(time.RFC3339, body.StartTime)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_time format, use ISO 8601 (e.g. 2026-04-10T18:00:00Z)"})
		return
	}

	endTime, err := time.Parse(time.RFC3339, body.EndTime)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_time format, use ISO 8601 (e.g. 2026-04-10T21:00:00Z)"})
		return
	}

	event := models.Event{
		Title:        body.Title,
		Description:  body.Description,
		Category:     body.Category,
		LocationName: body.LocationName,
		Location: models.Location{
			Type:        "Point",
			Coordinates: []float64{body.Longitude, body.Latitude},
		},
		EventType:   body.EventType,
		Visibility:  body.Visibility,
		CohostNames: body.CohostNames,
		StartTime:   startTime,
		EndTime:     endTime,
		IsFree:      body.IsFree,
		Price:       body.Price,
		Highlights:  body.Highlights,
	}

	created, err := services.CreateEvent(c.Request.Context(), event, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"event": created})
}

// GetEvent godoc
// @Summary Get a single event by ID
// @Tags Events
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Success 200 {object} map[string]interface{} "Event details"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Event not found"
// @Router /events/{id} [get]
func GetEvent(c *gin.Context) {
	eventID := c.Param("id")

	event, err := services.GetEvent(c.Request.Context(), eventID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"event": event})
}

// GetAllEvents godoc
// @Summary Get all events or filter by location
// @Description Returns all events. Pass lat, lng, and optional radius (km) to filter by proximity.
// @Tags Events
// @Produce json
// @Security BearerAuth
// @Param lat query number false "Latitude" example(12.97)
// @Param lng query number false "Longitude" example(77.59)
// @Param radius query number false "Radius in km (default 10)" example(10)
// @Success 200 {object} map[string]interface{} "List of events"
// @Failure 400 {object} map[string]string "Invalid query params"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Server error"
// @Router /events [get]
func GetAllEvents(c *gin.Context) {
	latStr := c.Query("lat")
	lngStr := c.Query("lng")
	radiusStr := c.DefaultQuery("radius", "10") // default 10 km

	// If lat & lng are provided, filter by nearby
	if latStr != "" && lngStr != "" {
		lat, err := strconv.ParseFloat(latStr, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid lat value"})
			return
		}
		lng, err := strconv.ParseFloat(lngStr, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid lng value"})
			return
		}
		radius, err := strconv.ParseFloat(radiusStr, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid radius value"})
			return
		}

		events, err := services.GetNearbyEvents(c.Request.Context(), lng, lat, radius)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch nearby events"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"events": events, "filter": "nearby", "radius_km": radius})
		return
	}

	// No location params — return all events
	events, err := services.GetAllEvents(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch events"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"events": events})
}

// JoinEvent godoc
// @Summary Join a public event directly
// @Description For public events, joins immediately. For private events, returns an error prompting the user to send a join request instead.
// @Tags Events
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Success 200 {object} map[string]string "Joined successfully"
// @Failure 400 {object} map[string]string "Already joined, private event, or event not found"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /events/{id}/join [post]
func JoinEvent(c *gin.Context) {
	userID := c.GetString("user_id")
	eventID := c.Param("id")

	if err := services.JoinEvent(c.Request.Context(), eventID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "joined event successfully"})
}

// RequestToJoinEvent godoc
// @Summary Send a join request for a private event
// @Description Sends a join request that the host must approve. Only works for private + visible events.
// @Tags Join Requests
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Success 201 {object} map[string]interface{} "Join request sent"
// @Failure 400 {object} map[string]string "Already requested, public event, or already a member"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /events/{id}/request-join [post]
func RequestToJoinEvent(c *gin.Context) {
	userID := c.GetString("user_id")
	eventID := c.Param("id")

	joinReq, err := services.RequestToJoinEvent(c.Request.Context(), eventID, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "join request sent", "request": joinReq})
}

// GetPendingRequests godoc
// @Summary Get pending join requests for an event (host only)
// @Tags Join Requests
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Success 200 {object} map[string]interface{} "List of pending requests"
// @Failure 400 {object} map[string]string "Not the host or event not found"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /events/{id}/requests [get]
func GetPendingRequests(c *gin.Context) {
	userID := c.GetString("user_id")
	eventID := c.Param("id")

	requests, err := services.GetPendingRequests(c.Request.Context(), eventID, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"requests": requests})
}

// ApproveJoinRequest godoc
// @Summary Approve a join request (host only)
// @Description Approves the request and adds the user as an attendee to the event.
// @Tags Join Requests
// @Produce json
// @Security BearerAuth
// @Param requestId path string true "Join Request ID"
// @Success 200 {object} map[string]string "Request approved"
// @Failure 400 {object} map[string]string "Not the host or request not found"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /join-requests/{requestId}/approve [post]
func ApproveJoinRequest(c *gin.Context) {
	userID := c.GetString("user_id")
	requestID := c.Param("requestId")

	if err := services.ApproveJoinRequest(c.Request.Context(), requestID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "join request approved, user added to event"})
}

// RejectJoinRequest godoc
// @Summary Reject a join request (host only)
// @Tags Join Requests
// @Produce json
// @Security BearerAuth
// @Param requestId path string true "Join Request ID"
// @Success 200 {object} map[string]string "Request rejected"
// @Failure 400 {object} map[string]string "Not the host or request not found"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /join-requests/{requestId}/reject [post]
func RejectJoinRequest(c *gin.Context) {
	userID := c.GetString("user_id")
	requestID := c.Param("requestId")

	if err := services.RejectJoinRequest(c.Request.Context(), requestID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "join request rejected"})
}

// LeaveEvent godoc
// @Summary Leave an event
// @Tags Events
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Success 200 {object} map[string]string "Left successfully"
// @Failure 400 {object} map[string]string "Host cannot leave or event not found"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /events/{id}/leave [post]
func LeaveEvent(c *gin.Context) {
	userID := c.GetString("user_id")
	eventID := c.Param("id")

	if err := services.LeaveEvent(c.Request.Context(), eventID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "left event successfully"})
}
