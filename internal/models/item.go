package models

import "gorm.io/gorm"

type Item struct {
	gorm.Model
	Name  string  `gorm:"not null" json:"name"`
	Stock int     `gorm:"not null" json:"stock"`
	Price float64 `gorm:"not null" json:"price"`
}
