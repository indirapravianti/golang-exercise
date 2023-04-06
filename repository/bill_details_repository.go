package repository

import (
	"fmt"

	"github.com/indirapravianti/model"
	"gorm.io/gorm"
)

type BillDetailsRepository interface {
	Create(newBillDetails *model.BillDetails) error
	List() ([]model.BillDetails, error)
	Get(id string) (*model.BillDetails, error)
}

type billDetailsRepository struct {
	db *gorm.DB
}

func (b *billDetailsRepository) Create(newBillDetails *model.BillDetails) error {
	result := b.db.Create(&newBillDetails)
	if result.Error != nil {
		return result.Error
	} else {
		fmt.Println("Successfully added new bill details")
	}
	return nil
}

func (b *billDetailsRepository) List() ([]model.BillDetails, error) {
	var billDetails []model.BillDetails
	result := b.db.Find(&billDetails)
	if err := result.Error; err != nil {
		return nil, err
	}
	return billDetails, nil
}

func (b *billDetailsRepository) Get(id string) (*model.BillDetails, error) {
	var farmer model.BillDetails
	result := b.db.First(&farmer, "id = ?", id)
	if err := result.Error; err != nil {
		return nil, err
	}
	return &farmer, nil
}

func NewBillDetailsRepository(db *gorm.DB) BillDetailsRepository {
	return &billDetailsRepository{db: db}
}
