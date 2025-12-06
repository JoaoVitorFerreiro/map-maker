package models

import "time"

type Category struct {
	ID int `json:"id"`
	Name string `json:"name"`
	Description string `json:"description"`
	CreatedAt time.Time `json:"created_at"`
}

type Location struct {
    ID         int       `json:"id"`
    Name       string    `json:"name"`
    Address    string    `json:"address,omitempty"`
    Latitude   float64   `json:"latitude"`
    Longitude  float64   `json:"longitude"`
    CategoryID int       `json:"category_id"`
    Category   *Category `json:"category,omitempty"`
    CreatedAt  time.Time `json:"created_at"`
    UpdatedAt  time.Time `json:"updated_at"`
}

type CreateLocationRequest struct {
    Name       string  `json:"name"`
    Address    string  `json:"address,omitempty"`
    Latitude   float64 `json:"latitude"`
    Longitude  float64 `json:"longitude"`
    CategoryID int     `json:"category_id"`
}

type UpdateLocationRequest struct {
    Name       string  `json:"name,omitempty"`
    Address    string  `json:"address,omitempty"`
    Latitude   float64 `json:"latitude,omitempty"`
    Longitude  float64 `json:"longitude,omitempty"`
    CategoryID int     `json:"category_id,omitempty"`
}

type CreateCategoryRequest struct {
    Name        string `json:"name"`
    Description string `json:"description"`
}

type UpdateCategoryRequest struct {
    Name        string `json:"name,omitempty"`
    Description string `json:"description,omitempty"`
}