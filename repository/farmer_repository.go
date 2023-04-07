package repository

import (
	"fmt"

	"github.com/indirapravianti/model"
	"github.com/indirapravianti/model/dto"
	"github.com/indirapravianti/utils/common"
	"gorm.io/gorm"
)

type FarmerRepository interface {
	BaseRepository[model.Farmer]
	BaseRepositoryPaging[model.Farmer]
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

func pagingValidate(requestQueryParams dto.RequestQueryParams) (dto.PaginationQuery, string) {
	var paginationQuery dto.PaginationQuery
	paginationQuery = common.GetPaginationParams(requestQueryParams.PaginationParam)
	orderQuery := "id"

	if requestQueryParams.QueryParams.Order != "" && requestQueryParams.QueryParams.Sort != "" {
		sorting :="ASC"
		if requestQueryParams.QueryParams.Sort == "desc" {
			sorting = "desc"
		}
		orderQuery = fmt.Sprintf("%s %s", requestQueryParams.QueryParams.Order, sorting)
	}
	return paginationQuery, orderQuery
}

func (f *farmerRepository) Paging(requestQueryParams dto.RequestQueryParams) ([]model.Farmer, dto.Paging, error) {
	paginationQuery, orderQuery := pagingValidate(requestQueryParams)
	var farmers []model.Farmer
	result := f.db.Order(orderQuery).Limit(paginationQuery.Take).Offset(paginationQuery.Skip).Find(&farmers).Error
	if result != nil {
		return nil, dto.Paging{}, result
	}

	var totalRows int64
	result = f.db.Model(&model.Farmer{}).Count(&totalRows).Error
	if result != nil {
		return nil, dto.Paging{}, result
	}

	return farmers, common.Paginate(paginationQuery.Page, paginationQuery.Take, int(totalRows)), nil
}

func NewFarmerRepository(db *gorm.DB) FarmerRepository {
	return &farmerRepository{db: db}
}
