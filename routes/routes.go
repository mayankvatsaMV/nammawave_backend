// package routes

// import (
// 	"nammawave-backend/controllers"
// 	"nammawave-backend/middleware"

// 	"github.com/gin-gonic/gin"
// )

// func RegisterRoutes(r *gin.Engine) {
// 	auth := r.Group("/auth")
// 	{
// 		// auth.POST("/signup", controllers.Signup)
// 		// auth.POST("/login", controllers.Login)
// 		auth.POST("/signup", controllers.Signup)
// 		auth.POST("/login", controllers.Login)
// 	}
// 	auth = r.Group("/user")
// 	auth.Use(middleware.AuthMiddleware())
// 	{
// 		auth.GET("/profile", controllers.GetProfile)
// 		auth.PUT("/profile", controllers.UpdateProfile)
// 	}

// 	// Event routes (all protected)
// 	events := r.Group("/events")
// 	events.Use(middleware.AuthMiddleware())
// 	{
// 		events.GET("", controllers.GetAllEvents)
// 		events.GET("/:id", controllers.GetEvent)
// 		events.POST("", controllers.CreateEvent)
// 		events.POST("/:id/join", controllers.JoinEvent)
// 		events.POST("/:id/leave", controllers.LeaveEvent)
// 		events.POST("/:id/request-join", controllers.RequestToJoinEvent)
// 		events.GET("/:id/requests", controllers.GetPendingRequests)
// 	}

// 	// Join request management routes (host actions)
// 	joinRequests := r.Group("/join-requests")
// 	joinRequests.Use(middleware.AuthMiddleware())
// 	{
// 		joinRequests.POST("/:requestId/approve", controllers.ApproveJoinRequest)
// 		joinRequests.POST("/:requestId/reject", controllers.RejectJoinRequest)
// 	}
// }

package routes

import (
	"nammawave-backend/controllers"
	"nammawave-backend/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {

	// 🔐 Auth routes
	auth := r.Group("/auth")
	{
		auth.POST("/signup", controllers.Signup)
		auth.POST("/login", controllers.Login)

		// 🔥 OTP routes
		auth.POST("/send-otp", controllers.SendOTPHandler)
		auth.POST("/verify-otp", controllers.VerifyOTPHandler)
	}

	// 👤 User routes (protected)
	user := r.Group("/user")
	user.Use(middleware.AuthMiddleware())
	{
		user.GET("/profile", controllers.GetProfile)
		user.PUT("/profile", controllers.UpdateProfile)

		// 🔥 Event Profile (NEW)
		user.POST("/event-profile", controllers.CreateEventProfile)
		user.GET("/event-profile", controllers.GetEventProfile)
		user.PUT("/event-profile", controllers.UpdateEventProfile)

		user.PUT("/event-profile/rating", controllers.UpdateRating)

		user.POST("/event-profile/badge", controllers.AddBadge)
		user.DELETE("/event-profile/badge", controllers.RemoveBadge)
	}

	// 🎉 Event routes (protected)
	events := r.Group("/events")
	events.Use(middleware.AuthMiddleware())
	{
		events.GET("", controllers.GetAllEvents)
		events.GET("/:id", controllers.GetEvent)
		events.POST("", controllers.CreateEvent)
		events.POST("/:id/join", controllers.JoinEvent)
		events.POST("/:id/leave", controllers.LeaveEvent)
		events.POST("/:id/request-join", controllers.RequestToJoinEvent)
		events.GET("/:id/requests", controllers.GetPendingRequests)
	}

	// 📩 Join request management (host actions)
	joinRequests := r.Group("/join-requests")
	joinRequests.Use(middleware.AuthMiddleware())
	{
		joinRequests.POST("/:requestId/approve", controllers.ApproveJoinRequest)
		joinRequests.POST("/:requestId/reject", controllers.RejectJoinRequest)
	}
}
