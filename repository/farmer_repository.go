package repository

import (
	"fmt"

	"github.com/indirapravianti/model"
	"gorm.io/gorm"
)

type FarmerRepository interface {
	BaseRepository[model.Farmer]
}

type farmerRepository struct {
	db *gorm.DB
}

func (f *farmerRepository) Create(newFarmer model.Farmer) error {
	result := f.db.Create(&newFarmer)
	if result.Error != nil {
		return result.Error
	} else {
		fmt.Println("Successfully added new farmer")
	}
	return nil
}

func (f *farmerRepository) Search(by map[string]any) ([]model.Farmer, error) {
	var farmers []model.Farmer
	result := f.db.Where(by).Find(&farmers)
	if err := result.Error; err != nil {
		return farmers, err
	}
	return farmers, nil
}

func (f *farmerRepository) List() ([]model.Farmer, error) {
	var farmers []model.Farmer
	result := f.db.Find(&farmers)
	if err := result.Error; err != nil {
		return nil, err
	}
	return farmers, nil
}

func (f *farmerRepository) Get(id string) (*model.Farmer, error) {
	var farmer model.Farmer
	result := f.db.First(&farmer, "id = ?", id)
	if err := result.Error; err != nil {
		return nil, err
	}
	return &farmer, nil
}

func (f *farmerRepository) Update(payload *model.Farmer) error {
	result := f.db.Updates(payload)
	if err := result.Error; err != nil {
		return err
	}
	return nil
}

func (f *farmerRepository) Delete(id string) error {
	return f.db.Delete(&model.Farmer{}, "id=?", id).Error
}

func NewFarmerRepository(db *gorm.DB) FarmerRepository {
	return &farmerRepository{db: db}
}
