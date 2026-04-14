package controllers

import (
	"nammawave-backend/services"

	"github.com/gin-gonic/gin"
)

// SignupRequest represents signup payload
type SignupRequest struct {
	Email    string `json:"email" binding:"required,email" example:"user@example.com"`
	Password string `json:"password" binding:"required,min=6" example:"secret123"`
}

// LoginRequest represents login payload
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email" example:"user@example.com"`
	Password string `json:"password" binding:"required" example:"secret123"`
}

// Signup godoc
// @Summary Register a new user
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body SignupRequest true "Signup payload"
// @Success 201 {object} map[string]string "User created"
// @Failure 400 {object} map[string]string "Validation error or user exists"
// @Router /auth/signup [post]
func Signup(c *gin.Context) {
	var body SignupRequest

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	user, err := services.Signup(c.Request.Context(), body.Email, body.Password)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, gin.H{
		"id":    user.ID.Hex(),
		"email": user.Email,
	})
}

// Login godoc
// @Summary Login and get tokens
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body LoginRequest true "Login payload"
// @Success 200 {object} map[string]interface{} "Tokens returned"
// @Failure 401 {object} map[string]string "Invalid credentials"
// @Router /auth/login [post]
func Login(c *gin.Context) {
	var body LoginRequest

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	res, err := services.Login(c.Request.Context(), body.Email, body.Password)
	if err != nil {
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}

	c.JSON(200, res)
}

// ProfileRequest represents profile update payload
type ProfileRequest struct {
	FullName   string `json:"full_name"`
	Email      string `json:"email"`
	ProfilePic string `json:"profile_pic"`
	InstaID    string `json:"insta_id"`
	LinkedIn   string `json:"linkedin"`

	Interests []string `json:"interests"`
	IsHost    bool     `json:"is_host"`

	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// UpdateProfile godoc
// @Summary Update user profile
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body ProfileRequest true "Profile data"
// @Success 200 {object} map[string]string "Profile updated"
// @Failure 400 {object} map[string]string "Validation error"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Server error"
// @Router /user/profile [put]
func UpdateProfile(c *gin.Context) {

	userID := c.GetString("user_id")

	var body ProfileRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := services.UpdateProfile(
		c.Request.Context(),
		userID,
		body.FullName,
		body.Email,
		body.ProfilePic,
		body.InstaID,
		body.LinkedIn,
		body.Interests,
		body.IsHost,
		body.Latitude,
		body.Longitude,
	)

	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "profile updated"})
}

// GetProfile godoc
// @Summary Get current user profile
// @Tags User
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "User profile"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "User not found"
// @Router /user/profile [get]
func GetProfile(c *gin.Context) {
	userID := c.GetString("user_id")

	user, err := services.GetProfile(c.Request.Context(), userID)
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"user": user})
}
