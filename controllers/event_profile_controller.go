package controllers

import (
	"nammawave-backend/services"

	"github.com/gin-gonic/gin"
)

// ================= CREATE PROFILE =================

// CreateEventProfile godoc
// @Summary Create event profile (usually after signup)
// @Tags EventProfile
// @Produce json
// @Security BearerAuth
// @Success 201 {object} map[string]interface{} "Created"
// @Failure 400 {object} map[string]string "Already exists"
// @Router /user/event-profile [post]
func CreateEventProfile(c *gin.Context) {

	userID := c.GetString("user_id")

	profile, err := services.CreateEventProfile(c.Request.Context(), userID)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, gin.H{
		"message": "event profile created",
		"profile": profile,
	})
}

// ================= GET PROFILE =================

// GetEventProfile godoc
// @Summary Get user event profile
// @Tags EventProfile
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Profile"
// @Failure 404 {object} map[string]string "Not found"
// @Router /user/event-profile [get]
func GetEventProfile(c *gin.Context) {

	userID := c.GetString("user_id")

	profile, err := services.GetEventProfile(c.Request.Context(), userID)
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"profile": profile})
}

// ================= UPDATE GENERIC =================

type UpdateEventProfileRequest struct {
	NammaPoints int      `json:"namma_points"`
	Attended    int      `json:"attended"`
	Hosted      int      `json:"hosted"`
	Tonight     int      `json:"tonight"`
	Rating      float64  `json:"rating"`
	MyBadges    []string `json:"my_badges"`
}

// UpdateEventProfile godoc
// @Summary Update event profile manually (admin/debug)
// @Tags EventProfile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body UpdateEventProfileRequest true "Update data"
// @Success 200 {object} map[string]string "Updated"
// @Router /user/event-profile [put]
func UpdateEventProfile(c *gin.Context) {

	userID := c.GetString("user_id")

	var body UpdateEventProfileRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	update := map[string]interface{}{}

	if body.NammaPoints != 0 {
		update["namma_points"] = body.NammaPoints
	}
	if body.Attended != 0 {
		update["attended"] = body.Attended
	}
	if body.Hosted != 0 {
		update["hosted"] = body.Hosted
	}
	if body.Tonight != 0 {
		update["tonight"] = body.Tonight
	}
	if body.Rating != 0 {
		update["rating"] = body.Rating
	}
	if len(body.MyBadges) > 0 {
		update["my_badges"] = body.MyBadges
	}

	err := services.UpdateEventProfile(userID, update)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to update profile"})
		return
	}

	c.JSON(200, gin.H{"message": "profile updated"})
}

// ================= RATING =================

type UpdateRatingRequest struct {
	Rating float64 `json:"rating" binding:"required"`
}

// UpdateRating godoc
// @Summary Update rating
// @Tags EventProfile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body UpdateRatingRequest true "Rating"
// @Success 200 {object} map[string]string "Updated"
// @Router /user/event-profile/rating [put]
func UpdateRating(c *gin.Context) {

	userID := c.GetString("user_id")

	var body UpdateRatingRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := services.UpdateUserRating(userID, body.Rating)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to update rating"})
		return
	}

	c.JSON(200, gin.H{"message": "rating updated"})
}

// ================= BADGES =================

type BadgeRequest struct {
	Badge string `json:"badge" binding:"required"`
}

// AddBadge godoc
// @Summary Add badge
// @Tags EventProfile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body BadgeRequest true "Badge"
// @Success 200 {object} map[string]string "Added"
// @Router /user/event-profile/badge [post]
func AddBadge(c *gin.Context) {

	userID := c.GetString("user_id")

	var body BadgeRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := services.AddUserBadge(userID, body.Badge)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to add badge"})
		return
	}

	c.JSON(200, gin.H{"message": "badge added"})
}

// RemoveBadge godoc
// @Summary Remove badge
// @Tags EventProfile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body BadgeRequest true "Badge"
// @Success 200 {object} map[string]string "Removed"
// @Router /user/event-profile/badge [delete]
func RemoveBadge(c *gin.Context) {

	userID := c.GetString("user_id")

	var body BadgeRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := services.RemoveUserBadge(userID, body.Badge)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to remove badge"})
		return
	}

	c.JSON(200, gin.H{"message": "badge removed"})
}
