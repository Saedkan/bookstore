package models

import "time"

type Favorite struct {
	UserID int `json:"user_id"`
	BookID int `json:"book_id"`
	CreatedAt time.Time `json:"created_at"`
}

type FavoriteBookResponse struct {
	BookID int `json:"book_id"`
	Title string `json:"title"`
	AuthorID int `json:"author_id"`
	Author string `json:"author_name"`
	Price float64 `json:"price"`
	AddedAt time.Time `json:"added_at"`
}