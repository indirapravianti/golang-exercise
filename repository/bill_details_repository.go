package repository

import (
	"fmt"

	"github.com/indirapravianti/model"
	"github.com/indirapravianti/model/dto"
	"github.com/indirapravianti/utils/common"
	"gorm.io/gorm"
)

type BillDetailsRepository interface {
	BaseRepository[model.BillDetails]
	BaseRepositoryPaging[model.BillDetails]
}

type billDetailsRepository struct {
	db *gorm.DB
}

// func (bd *billDetailsRepository) Create(newBillDetails *model.BillDetails) error {
// 	result := bd.db.Create(&newBillDetails)
// 	if result.Error != nil {
// 		return result.Error
// 	} else {
// 		fmt.Println("Successfully added new bill detail")
// 	}
// 	return nil
// }

func (bd *billDetailsRepository) Search(by map[string]any) ([]model.BillDetails, error) {
	var farmers []model.BillDetails
	fmt.Println(by)
	result := bd.db.Where(by).Find(&farmers)
	if err := result.Error; err != nil {
		return farmers, err
	}
	return farmers, nil
}

func (bd *billDetailsRepository) List() ([]model.BillDetails, error) {
	var farmers []model.BillDetails
	result := bd.db.Find(&farmers)
	if err := result.Error; err != nil {
		return nil, err
	}
	return farmers, nil
}

func (bd *billDetailsRepository) Get(id string) (*model.BillDetails, error) {
	var billDetails model.BillDetails
	result := bd.db.First(&billDetails, "id = ?", id)
	if err := result.Error; err != nil {
		return nil, err
	}
	return &billDetails, nil
}

func (bd *billDetailsRepository) Update(payload *model.BillDetails) error {
	return bd.db.Save(payload).Error
}

func (bd *billDetailsRepository) Delete(id string) error {
	return bd.db.Delete(&model.BillDetails{}, "id=?", id).Error
}

func (bd *billDetailsRepository) Paging(requestQueryParams dto.RequestQueryParams) ([]model.BillDetails, dto.Paging, error) {
	paginationQuery, orderQuery := pagingValidate(requestQueryParams)
	var farmers []model.BillDetails
	result := bd.db.Order(orderQuery).Limit(paginationQuery.Take).Offset(paginationQuery.Skip).Find(&farmers).Error
	if result != nil {
		return nil, dto.Paging{}, result
	}

	var totalRows int64
	result = bd.db.Model(&model.BillDetails{}).Count(&totalRows).Error
	if result != nil {
		return nil, dto.Paging{}, result
	}

	return farmers, common.Paginate(paginationQuery.Page, paginationQuery.Take, int(totalRows)), nil
}

func NewBillDetailsRepository(db *gorm.DB) BillDetailsRepository {
	return &billDetailsRepository{db: db}
}
