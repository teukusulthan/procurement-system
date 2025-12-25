package services

import (
	"errors"

	"gorm.io/gorm"

	"procurement-system/internal/models"
)

type PurchasingService struct {
	db *gorm.DB
}

func NewPurchasingService(db *gorm.DB) *PurchasingService {
	return &PurchasingService{db: db}
}

type PurchaseItemInput struct {
	ItemID uint `json:"item_id"`
	Qty    int  `json:"qty"`
}

func (s *PurchasingService) Create(
	userID uint,
	supplierID uint,
	items []PurchaseItemInput,
) error {

	return s.db.Transaction(func(tx *gorm.DB) error {

		if len(items) == 0 {
			return errors.New("items cannot be empty")
		}

		purchase := models.Purchasing{
			SupplierID: supplierID,
			UserID:     userID,
		}

		if err := tx.Create(&purchase).Error; err != nil {
			return err
		}

		var grandTotal float64

		for _, item := range items {
			var dbItem models.Item

			if err := tx.First(&dbItem, item.ItemID).Error; err != nil {
				return errors.New("item not found")
			}

			if dbItem.Stock < item.Qty {
				return errors.New("stock not enough")
			}

			subTotal := float64(item.Qty) * dbItem.Price
			grandTotal += subTotal

			detail := models.PurchasingDetail{
				PurchasingID: purchase.ID,
				ItemID:       dbItem.ID,
				Qty:          item.Qty,
				SubTotal:     subTotal,
			}

			if err := tx.Create(&detail).Error; err != nil {
				return err
			}

			if err := tx.Model(&dbItem).
				Update("stock", dbItem.Stock-item.Qty).Error; err != nil {
				return err
			}
		}

		return tx.Model(&purchase).
			Update("grand_total", grandTotal).Error
	})
}
