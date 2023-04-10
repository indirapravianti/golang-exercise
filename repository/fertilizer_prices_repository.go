package repository

import (
	"github.com/indirapravianti/model"
	"github.com/indirapravianti/model/dto"
	"github.com/indirapravianti/utils/common"
	"gorm.io/gorm"
)

type FertilizerPricesRepository interface {
	BaseRepository[model.Fertilizer_Prices]
	BaseRepositoryPaging[model.Fertilizer_Prices]
	SetInactive(payload string) error
}

type fpRepository struct {
	db *gorm.DB
}

// func (f *fpRepository) Create(newFerPrice model.Fertilizer_Prices) error {
// 	result := f.db.Create(&newFerPrice)
// 	if result.Error != nil {
// 		return result.Error
// 	} else {
// 		fmt.Println("Successfully added new fertilizer price")
// 	}
// 	return nil
// }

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
	return f.db.Save(payload).Error
}

func (f *fpRepository) SetInactive(payload string) error {
	result := f.db.Model(&model.Fertilizer_Prices{}).Where("id = ?", payload).Update("isActive", false).Error
	if result != nil {
		return result
	}

	return nil
}

func (f *fpRepository) Delete(id string) error {
	return f.db.Delete(&model.Fertilizer_Prices{}, "id=?", id).Error
}

func (f *fpRepository) Paging(requestQueryParams dto.RequestQueryParams) ([]model.Fertilizer_Prices, dto.Paging, error) {
	paginationQuery, orderQuery := pagingValidate(requestQueryParams)
	var fertilizerPrices []model.Fertilizer_Prices
	result := f.db.Order(orderQuery).Limit(paginationQuery.Take).Offset(paginationQuery.Skip).Find(&fertilizerPrices).Error
	if result != nil {
		return nil, dto.Paging{}, result
	}

	var totalRows int64
	result = f.db.Model(&model.Fertilizer{}).Count(&totalRows).Error
	if result != nil {
		return nil, dto.Paging{}, result
	}

	return fertilizerPrices, common.Paginate(paginationQuery.Page, paginationQuery.Take, int(totalRows)), nil
}

func NewFPRepository(db *gorm.DB) FertilizerPricesRepository {
	return &fpRepository{db: db}
}
