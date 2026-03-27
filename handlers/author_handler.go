package handlers

import (
	"bookstore/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

var (
	Authors = []models.Author{}
	NextAuthorID = 1
)

func GetAuthors(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H {
		"data": Authors,
		"total": len(Authors),
	})
}

func CreateAuthor(c *gin.Context) {
	var author models.Author

	if err := c.ShouldBindJSON(&author); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if strings.TrimSpace(author.Name) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name is required"})
		return
	}

	author.ID = NextAuthorID
	NextAuthorID++
	Authors = append(Authors, author)

	c.JSON(http.StatusCreated, author)
}