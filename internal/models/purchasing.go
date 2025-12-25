package models

import "gorm.io/gorm"

type Purchasing struct {
	gorm.Model
	SupplierID uint
	UserID     uint
	GrandTotal float64

	Details []PurchasingDetail `gorm:"foreignKey:PurchasingID"`
}
