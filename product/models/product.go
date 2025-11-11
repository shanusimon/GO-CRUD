package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	Name        string  `json:"name"` //JSON key when converting to/from API
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Status      string  `json:"status"`
}

