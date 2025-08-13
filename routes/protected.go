package routes

import (
	"auth-api/controllers"
	"auth-api/middleware"

	"github.com/gin-gonic/gin"
)

func ProtectedRoutes(router *gin.Engine) {
	protected := router.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	protected.GET("/dashboard", controllers.ProtectedEndpoint)
}
