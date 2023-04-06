package repository

import (
	"fmt"

	"github.com/indirapravianti/model"
	"gorm.io/gorm"
)

type FertilizerPricesRepository interface {
	BaseRepository[model.Fertilizer_Prices]
}

type fpRepository struct {
	db *gorm.DB
}

func (f *fpRepository) Create(newFerPrice model.Fertilizer_Prices) error {
	result := f.db.Create(&newFerPrice)
	if result.Error != nil {
		return result.Error
	} else {
		fmt.Println("Successfully added new fertilizer price")
	}
	return nil
}

func (f *fpRepository) Search(by map[string]any) ([]model.Fertilizer_Prices, error) {
	var fertilizerPrice []model.Fertilizer_Prices
	result := f.db.Where(by).Find(&fertilizerPrice)
	if err := result.Error; err != nil {
		return fertilizerPrice, err
	}
	return fertilizerPrice, nil
}

func (f *fpRepository) List() ([]model.Fertilizer_Prices, error) {
	var fertilizerPrice []model.Fertilizer_Prices
	result := f.db.Find(&fertilizerPrice)
	if err := result.Error; err != nil {
		return nil, err
	}
	return fertilizerPrice, nil
}

func (f *fpRepository) Get(id string) (*model.Fertilizer_Prices, error) {
	var fertilizerPrice model.Fertilizer_Prices
	result := f.db.First(&fertilizerPrice, "id = ?", id)
	if err := result.Error; err != nil {
		return nil, err
	}
	return &fertilizerPrice, nil
}

func (f *fpRepository) Update(payload *model.Fertilizer_Prices) error {
	result := f.db.Updates(payload)
	if err := result.Error; err != nil {
		return err
	}
	return nil
}

func (f *fpRepository) Delete(id string) error {
	return f.db.Delete(&model.Fertilizer_Prices{}, "id=?", id).Error
}

func NewFPRepository(db *gorm.DB) FertilizerPricesRepository {
	return &fpRepository{db: db}
}
