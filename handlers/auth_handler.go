package handlers

import (
	"bookstore/middleware"
	"bookstore/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LoginRequest struct {
	UserID int `json:"user_id" binding:"required"`
}

func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := utils.GenerateToken(req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user_id": req.UserID,
	})
}

func GetCurrentUser(c *gin.Context) {
	userID := middleware.GetUserID(c)
	c.JSON(http.StatusOK, gin.H{
		"user_id": userID,
	})
}