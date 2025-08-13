package main

import (
	"auth-api/config"
	"auth-api/routes"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "auth-api/docs"
)

// @title Advanced Auth API
// @version 1.0
// @description This is an advanced authentication API with JWT built using Gin and PostgreSQL.

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	config.ConnectDatabase()

	r := gin.Default()

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	routes.AuthRoutes(r)
	routes.ProtectedRoutes(r)

	r.Run(":8080")
}
