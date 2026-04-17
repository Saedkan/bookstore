package main

import (
	"bookstore/handlers"
    "bookstore/middleware"
	"bookstore/models"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	initTestData()

    r.POST("/login", handlers.Login)

	bookRoutes := r.Group("/books")
	{
		bookRoutes.GET("", handlers.GetBooks)
		bookRoutes.GET("/:id", handlers.GetBookByID)
	}

    protected := r.Group("/")
    protected.Use(middleware.AuthMiddleware())
    {
        protected.GET("/books/favorites", handlers.GetFavoriteBooks)
        protected.PUT("/books/:bookId/favorites", handlers.AddToFavorites)
        protected.DELETE("/books/:bookId/favorites", handlers.RemoveFromFavorites)
        protected.GET("/books/:bookId/favorites/check", handlers.IsFavorite)

        protected.POST("", handlers.CreateBook)
        protected.PUT("/:id", handlers.UpdateBook)
        protected.DELETE("/:id", handlers.DeleteBook)

        protected.GET("/authors", handlers.GetAuthors)
        protected.POST("/authors", handlers.CreateAuthor)

        protected.GET("", handlers.GetCategories)
        protected.POST("", handlers.CreateCategory)

        protected.GET("/me", handlers.GetCurrentUser)
    }

	r.Run(":8080")
}

func initTestData() {
    handlers.Authors = append(handlers.Authors,
        models.Author{ID: 1, Name: "Джордж Оруэлл"},
        models.Author{ID: 2, Name: "Джейн Остин"},
        models.Author{ID: 3, Name: "Фёдор Достоевский"},
        models.Author{ID: 4, Name: "Лев Толстой"},
        models.Author{ID: 5, Name: "Эрнест Хемингуэй"},
    )
    handlers.NextAuthorID = 6
    
    handlers.Categories = append(handlers.Categories,
        models.Category{ID: 1, Name: "Роман"},
        models.Category{ID: 2, Name: "Фантастика"},
        models.Category{ID: 3, Name: "Драма"},
        models.Category{ID: 4, Name: "Приключения"},
        models.Category{ID: 5, Name: "Поэзия"},
    )
    handlers.NextCategoryID = 6
    
    handlers.Books = append(handlers.Books,
        models.Book{ID: 1, Title: "1984", AuthorID: 1, CategoryID: 2, Price: 899},
        models.Book{ID: 2, Title: "Гордость и предубеждение", AuthorID: 2, CategoryID: 1, Price: 749},
        models.Book{ID: 3, Title: "Преступление и наказание", AuthorID: 3, CategoryID: 3, Price: 999},
        models.Book{ID: 4, Title: "Анна Каренина", AuthorID: 4, CategoryID: 1, Price: 1199},
        models.Book{ID: 5, Title: "Старик и море", AuthorID: 5, CategoryID: 4, Price: 499},
        models.Book{ID: 6, Title: "Скотный двор", AuthorID: 1, CategoryID: 2, Price: 649},
    )
    handlers.NextBookID = 7
}