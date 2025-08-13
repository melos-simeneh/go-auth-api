package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ProtectedEndpoint godoc
// @Summary Protected endpoint example
// @Description Shows example of JWT protected route
// @Tags protected
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Router /api/dashboard [get]
func ProtectedEndpoint(c *gin.Context) {
	userID := c.GetInt("user_id")
	c.JSON(http.StatusOK, gin.H{"message": "Welcome to the protected route", "user_id": userID})
}
