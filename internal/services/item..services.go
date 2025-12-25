package services

import (
	"gorm.io/gorm"

	"procurement-system/internal/models"
)

type ItemService struct {
	db *gorm.DB
}

func NewItemService(db *gorm.DB) *ItemService {
	return &ItemService{db: db}
}

func (s *ItemService) Create(item *models.Item) error {
	return s.db.Create(item).Error
}

func (s *ItemService) GetAll() ([]models.Item, error) {
	var items []models.Item
	err := s.db.Find(&items).Error
	return items, err
}
