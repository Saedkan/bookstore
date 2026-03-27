package handlers

import (
	"bookstore/models"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

var (
	Books = []models.Book{}
	NextBookID = 1
)

func GetBooks(c *gin.Context) {
	categoryID := c.Query("category_id")
	authorID := c.Query("author_id")

	page,_ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize,_ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	if page < 1 {
		page = 1
	}
    if pageSize < 1 {
		pageSize = 10
	}

	filteredBooks := []models.Book{}
	for _, book := range Books {
		if categoryID != "" {
			catID, _ := strconv.Atoi(categoryID)
			if book.CategoryID != catID {
				continue
			}
		}
		if authorID != "" {
			authID, _ :=  strconv.Atoi(authorID)
			if book.AuthorID != authID {
				continue
			}
		}
		filteredBooks = append(filteredBooks, book)
	}

	start := (page - 1) * pageSize
	end := start + pageSize

	if start > len(filteredBooks) {
		c.JSON(http.StatusOK, gin.H{
			"data": []models.Book{},
			"total": 0,
			"page": page,
			"pageSize": pageSize,
		})
		return
	}

	if end > len(filteredBooks) {
		end = len(filteredBooks)
	}

	c.JSON(http.StatusOK, gin.H{
		"data": filteredBooks[start:end],
		"total": len(filteredBooks),
		"page": page,
		"pageSize": pageSize,
	})
}

func CreateBook(c *gin.Context) {
	var book models.Book

	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if strings.TrimSpace(book.Title) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title is required"})
		return
	}

	if book.Price <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Price must be greater than 0"})
		return
	}

	if book.AuthorID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid AuthorID is required"})
		return
	}

	if book.CategoryID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid CategoryID is required"})
		return
	}

	authorExists := false
	for _, a := range Authors {
		if a.ID == book.AuthorID {
			authorExists = true
			break
		}
	}

	if !authorExists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Author not found"})
		return
	}

	categoryExists := false
	for _, cat := range Categories {
		if cat.ID == book.CategoryID {
			categoryExists = true
			break
		}
	}

	if !categoryExists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Category not found"})
		return
	}

	book.ID = NextBookID
	NextBookID++
	Books = append(Books, book)

	c.JSON(http.StatusCreated, book)
}

func GetBookByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	for _, book := range Books {
		if book.ID == id {
			c.JSON(http.StatusOK, book)
			return
		}
	}
	
	c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
}

func UpdateBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var updatedBook models.Book
	if err := c.ShouldBindJSON(&updatedBook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	    return
	}

	if strings.TrimSpace(updatedBook.Title) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title is required"})
		return
	}

	if updatedBook.Price <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Price must better than 0"})
		return
	}

	for i, book := range Books {
		if book.ID == id {
			updatedBook.ID = id
			Books[i] = updatedBook
			c.JSON(http.StatusOK, updatedBook)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
}

func DeleteBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	for i, book := range Books {
		if book.ID == id {
			Books = append(Books[:i], Books[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "Book deleted success fully"})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
}