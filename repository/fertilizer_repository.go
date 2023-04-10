package repository

import (
	"fmt"

	"github.com/indirapravianti/model"
	"github.com/indirapravianti/model/dto"
	"github.com/indirapravianti/utils/common"
	"gorm.io/gorm"
)

type FertilizerRepository interface {
	BaseRepository[model.Fertilizer]
	BaseRepositoryPaging[model.Fertilizer]
	UpdateStock(id string, qtyBought int) error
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
	return f.db.Save(&payload).Error
}

func (f *fertilizerRepository) Delete(id string) error {
	return f.db.Delete(&model.Fertilizer{}, "id=?", id).Error
}

func (f *fertilizerRepository) Paging(requestQueryParams dto.RequestQueryParams) ([]model.Fertilizer, dto.Paging, error) {
	paginationQuery, orderQuery := pagingValidate(requestQueryParams)
	var fertilizers []model.Fertilizer
	result := f.db.Order(orderQuery).Limit(paginationQuery.Take).Offset(paginationQuery.Skip).Find(&fertilizers).Error
	if result != nil {
		return nil, dto.Paging{}, result
	}

	var totalRows int64
	result = f.db.Model(&model.Fertilizer{}).Count(&totalRows).Error
	if result != nil {
		return nil, dto.Paging{}, result
	}

	return fertilizers, common.Paginate(paginationQuery.Page, paginationQuery.Take, int(totalRows)), nil
}

func (f *fertilizerRepository) UpdateStock(id string, qtyBought int) error {
	result := f.db.Model(&model.Fertilizer{}).Where("id = ?", id).Update("stock", gorm.Expr("stock - ?", qtyBought))
	if err := result.Error; err != nil {
		return err
	}
	return nil
}

func NewFertilizerRepository(db *gorm.DB) FertilizerRepository {
	return &fertilizerRepository{db: db}
}
