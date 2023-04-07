package repository

import (
	"fmt"

	"github.com/indirapravianti/model"
	"github.com/indirapravianti/model/dto"
	"github.com/indirapravianti/utils/common"
	"gorm.io/gorm"
)

type PlantRepository interface {
	BaseRepository[model.Plant]
	BaseRepositoryPaging[model.Plant]
}

type plantRepository struct {
	db *gorm.DB
}

func (p *plantRepository) Create(newPlant model.Plant) error {
	result := p.db.Create(&newPlant)
	if result.Error != nil {
		return result.Error
	} else {
		fmt.Println("Successfully added new plant")
	}
	return nil
}

func (p *plantRepository) Search(by map[string]any) ([]model.Plant, error) {
	var plants []model.Plant
	result := p.db.Where(by).Find(&plants)
	if err := result.Error; err != nil {
		return plants, err
	}
	return plants, nil
}

func (p *plantRepository) List() ([]model.Plant, error) {
	var plants []model.Plant
	result := p.db.Find(&plants)
	if err := result.Error; err != nil {
		return nil, err
	}
	return plants, nil
}

func (p *plantRepository) Get(id string) (*model.Plant, error) {
	var plant model.Plant
	result := p.db.First(&plant, "id = ?", id)
	if err := result.Error; err != nil {
		return nil, err
	}
	return &plant, nil
}

func (p *plantRepository) Update(payload *model.Plant) error {
	result := p.db.Updates(payload)
	if err := result.Error; err != nil {
		return err
	}
	return nil
}

func (p *plantRepository) Delete(id string) error {
	return p.db.Delete(&model.Plant{}, "id=?", id).Error
}

func (p *plantRepository) Paging(requestQueryParams dto.RequestQueryParams) ([]model.Plant, dto.Paging, error) {
	paginationQuery, orderQuery := pagingValidate(requestQueryParams)
	var plants []model.Plant
	result := p.db.Order(orderQuery).Limit(paginationQuery.Take).Offset(paginationQuery.Skip).Find(&plants).Error
	if result != nil {
		return nil, dto.Paging{}, result
	}

	var totalRows int64
	result = p.db.Model(&model.Plant{}).Count(&totalRows).Error
	if result != nil {
		return nil, dto.Paging{}, result
	}

	return plants, common.Paginate(paginationQuery.Page, paginationQuery.Take, int(totalRows)), nil
}

func NewPlantRepository(db *gorm.DB) PlantRepository {
	return &plantRepository{db: db}
}
