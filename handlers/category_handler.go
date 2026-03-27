package handlers

import (
	"bookstore/models"
    "net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

var (
	Categories = []models.Category{}
	NextCategoryID = 1
)

func GetCategories(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"data": Categories,
		"total": len(Categories),
	})
}

func CreateCategory(c *gin.Context) {
	var category models.Category

	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if strings.TrimSpace(category.Name) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name is required"})
		return
	}

	category.ID = NextCategoryID
	NextCategoryID++
	Categories = append(Categories, category)

	c.JSON(http.StatusCreated, category)
}