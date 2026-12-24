package route

import (
	"ticketing-system/handler"
	"ticketing-system/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(router *gin.Engine, userHandler *handler.UserHandler) {
	rg := router.Group("/api/users")
	{
		rg.GET("", userHandler.GetAllUser)
	}
}

func RegisterAuthRoutes(router *gin.Engine, authHandler *handler.AuthHandler) {
	rg := router.Group("/api/auth")
	{
		rg.POST("/register", authHandler.Register)
		rg.POST("/login", authHandler.Login)
		rg.POST("/refresh", authHandler.RefreshToken)                         // Refresh Token
		rg.GET("/verify", authHandler.VerifyMail)                             // Verify mail callback
		rg.Use(middleware.AuthHandler()).GET("/profile", authHandler.Profile) // Protected
	}
}

func RegisterEventRoutes(router *gin.Engine, eventHandler *handler.EventHandler) {
	rg := router.Group("/api/admin/events")
	rg.Use(middleware.AuthHandler()).Use(middleware.AdminHandler())
	{
		rg.GET("", eventHandler.GetAllEvents)
		rg.GET("/:id", eventHandler.GetEventDetails)
		rg.POST("", eventHandler.CreateEvent)

	}
}

// RegisterUserSeatsRoutes TODO: implement seats holding endpoints
func RegisterUserSeatsRoutes(router *gin.Engine, seatHandler *handler.SeatHandler) {
	rg := router.Group("/api/events/v1/:eventDayId/seats")
	rg.Use(middleware.AuthHandler())
	{
		rg.GET("/", seatHandler.GetSeatMap)    // get initial seat map (combined Postgres and Redis data)
		rg.POST("/hold", seatHandler.HoldSeat) // hold seats in Redis with TTL
		//rg.DELETE("/release", seatHandler.GetAllEvents)  // release held seats from Redis
		//rg.POST("/hold/renew", seatHandler.GetAllEvents) // extend hold seats
	}
}

func RegisterBookingRoutes(router *gin.Engine, eventHandler *handler.EventHandler) {
	rg := router.Group("/api/bookings/v1")
	rg.Use(middleware.AuthHandler())
	{
		rg.POST("/:eventDayId/:holdId/confirm", eventHandler.GetAllEvents) // confirm booking, persist held seats in DB (TODO:  idempotency must implement)
	}
}
