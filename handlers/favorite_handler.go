package handlers

import (
	"bookstore/middleware"
	"bookstore/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	Favorites = []models.Favorite{}
)

func AddToFavorites(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	bookID, err := strconv.Atoi(c.Param("bookId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":"Invalid book ID"})
		return
	}

	bookExists := false
	for _, book := range Books {
		if book.ID == bookID {
			bookExists = true
			break
		}
	}
	if !bookExists {
		c.JSON(http.StatusNotFound, gin.H{"error":"Book not found"})
		return
	}

	for _, fav := range Favorites {
		if fav.UserID == userID && fav.BookID == bookID {
			c.JSON(http.StatusConflict, gin.H{"error":"Book already in favorites"})
			return
		}
	}

	favorite := models.Favorite{
		UserID: userID,
		BookID: bookID,
		CreatedAt: time.Now(),
	}
	Favorites = append(Favorites, favorite)

	c.JSON(http.StatusOK, gin.H{
		"message": "Book added to favorites",
		"book_id": bookID,
	})
}

func RemoveFromFavorites(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error":"User not authenticated"})
		return
	}

	bookID, err := strconv.Atoi(c.Param("bookId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	for i, fav := range Favorites {
		if fav.UserID == userID && fav.BookID == bookID {
			Favorites = append(Favorites[:i], Favorites[i+1:]...)
			c.JSON(http.StatusOK, gin.H{
				"message":"Book removed from favorites",
				"book_id": bookID,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Book not found in favorites"})
}

func GetFavoriteBooks(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page","1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize","10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	var favoriteBooks []models.FavoriteBookResponse
	for _, fav := range Favorites {
		if fav.UserID == userID {
			for _, book := range Books {
				if book.ID == fav.BookID {
					authorName := ""
					for _, author := range Authors {
						if author.ID == book.AuthorID {
							authorName = author.Name
							break
						}
					}
					favoriteBooks = append(favoriteBooks, models.FavoriteBookResponse{
						BookID: book.ID,
						Title: book.Title,
						AuthorID: book.AuthorID,
						Author: authorName,
						Price: book.Price,
						AddedAt: fav.CreatedAt,
					})
					break
				}
			}
		}
	}

	total := len(favoriteBooks)
	start := (page - 1) * pageSize
	end := start + pageSize

	if start > total {
		c.JSON(http.StatusOK, gin.H{
			"data": []models.FavoriteBookResponse{},
			"total": 0,
			"page": page,
			"pageSize": pageSize,
		})
		return
	}

	if end > total {
		end = total
	}

	c.JSON(http.StatusOK, gin.H{
		"data": favoriteBooks[start:end],
		"total": total,
		"page": page,
		"pageSize": pageSize,
	})
}

func IsFavorite(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	bookID, err := strconv.Atoi(c.Param("bookId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	for _, fav := range Favorites {
		if fav.UserID == userID && fav.BookID == bookID {
			c.JSON(http.StatusOK, gin.H{"is_favorite": true})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"is_favorite": false})
}