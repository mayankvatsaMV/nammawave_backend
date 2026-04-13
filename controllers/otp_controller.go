package controllers

import (
	"nammawave-backend/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 📤 Send OTP
func SendOTPHandler(c *gin.Context) {
	var req struct {
		Identifier string `json:"identifier" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "identifier is required",
		})
		return
	}

	// use request context
	ctx := c.Request.Context()

	err := services.SendOTP(ctx, req.Identifier)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "OTP sent successfully",
	})
}

// ✅ Verify OTP
func VerifyOTPHandler(c *gin.Context) {
	var req struct {
		Identifier string `json:"identifier" binding:"required"`
		Code       string `json:"code" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "identifier and code are required",
		})
		return
	}

	ctx := c.Request.Context()

	err := services.VerifyOTP(ctx, req.Identifier, req.Code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "OTP verified successfully",
	})
}
