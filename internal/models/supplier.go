package models

import "gorm.io/gorm"

type Supplier struct {
	gorm.Model
	Name    string `gorm:"not null" json:"name"`
	Email   string `json:"email"`
	Address string `json:"address"`
}
