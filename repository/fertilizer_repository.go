package repository

import (
	"fmt"

	"github.com/indirapravianti/model"
	"gorm.io/gorm"
)

type FertilizerRepository interface {
	BaseRepository[model.Fertilizer]
}

type fertilizerRepository struct {
	db *gorm.DB
}

func (f *fertilizerRepository) Create(newFertilizer model.Fertilizer) error {
	result := f.db.Create(&newFertilizer)
	if result.Error != nil {
		return result.Error
	} else {
		fmt.Println("Successfully added new fertilizer")
	}
	return nil
}

func (f *fertilizerRepository) Search(by map[string]any) ([]model.Fertilizer, error) {
	var fertilizers []model.Fertilizer
	result := f.db.Where(by).Find(&fertilizers)
	if err := result.Error; err != nil {
		return fertilizers, err
	}
	return fertilizers, nil
}

func (f *fertilizerRepository) List() ([]model.Fertilizer, error) {
	var fertilizers []model.Fertilizer
	result := f.db.Find(&fertilizers)
	if err := result.Error; err != nil {
		return nil, err
	}
	return fertilizers, nil
}

func (f *fertilizerRepository) Get(id string) (*model.Fertilizer, error) {
	var fertilizer model.Fertilizer
	result := f.db.First(&fertilizer, "id = ?", id)
	if err := result.Error; err != nil {
		return nil, err
	}
	return &fertilizer, nil
}

func (f *fertilizerRepository) Update(payload *model.Fertilizer) error {
	result := f.db.Updates(payload)
	if err := result.Error; err != nil {
		return err
	}
	return nil
}

func (f *fertilizerRepository) Delete(id string) error {
	return f.db.Delete(&model.Fertilizer{}, "id=?", id).Error
}

func NewFertilizerRepository(db *gorm.DB) FertilizerRepository {
	return &fertilizerRepository{db: db}
}
