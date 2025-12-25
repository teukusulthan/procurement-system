package services

import (
	"gorm.io/gorm"

	"procurement-system/internal/models"
)

type SupplierService struct {
	db *gorm.DB
}

func NewSupplierService(db *gorm.DB) *SupplierService {
	return &SupplierService{db: db}
}

func (s *SupplierService) Create(supplier *models.Supplier) error {
	return s.db.Create(supplier).Error
}

func (s *SupplierService) GetAll() ([]models.Supplier, error) {
	var suppliers []models.Supplier
	err := s.db.Find(&suppliers).Error
	return suppliers, err
}
