package repository

import (
	"fmt"

	"github.com/indirapravianti/model"
	"github.com/indirapravianti/model/dto"
	"github.com/indirapravianti/utils/common"
	"gorm.io/gorm"
)

type BillRepository interface {
	// BaseRepository[model.Bill]
	Create(newBill *model.Bill) error
	List() ([]model.Bill, error)
	Get(id string) (*model.Bill, error)
	Delete(id string) error
	Search(by map[string]string) ([]model.Bill, error)
	BaseRepositoryPaging[model.Bill]
	FilterSalesByDay(timeType string) ([]model.SalesByDay, error)
	FilterSalesByMonth(timeType string) ([]model.SalesByMonth, error)
	FilterSalesByYear(timeType string) ([]model.SalesByYear, error)
}

type billRepository struct {
	db *gorm.DB
}

func (b *billRepository) FilterSalesByMonth(timeType string) ([]model.SalesByMonth, error) {
	var sales []model.SalesByMonth
	query := fmt.Sprintf("date_trunc('month', date) as month, count(*) as total")
	result := b.db.Debug().Model(&model.Bill{}).Select(query).Group(timeType).Find(&sales)
	if result.Error != nil {
		return []model.SalesByMonth{}, result.Error
	}
	return sales, nil
}

func (b *billRepository) FilterSalesByYear(timeType string) ([]model.SalesByYear, error) {
	var sales []model.SalesByYear
	query := fmt.Sprintf("date_trunc('year', date) as year, count(*) as total")
	result := b.db.Debug().Model(&model.Bill{}).Select(query).Group(timeType).Find(&sales)
	if result.Error != nil {
		return []model.SalesByYear{}, result.Error
	}
	return sales, nil
}

func (b *billRepository) FilterSalesByDay(timeType string) ([]model.SalesByDay, error) {
	var sales []model.SalesByDay
	query := fmt.Sprintf("date_trunc('day', date) as day, count(*) as total")
	result := b.db.Debug().Model(&model.Bill{}).Select(query).Group(timeType).Find(&sales)
	if result.Error != nil {
		return []model.SalesByDay{}, result.Error
	}
	return sales, nil
}

func (b *billRepository) Create(newBill *model.Bill) error {
	result := b.db.Create(&newBill)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (b *billRepository) List() ([]model.Bill, error) {
	var bills []model.Bill
	result := b.db.Preload("Farmer").Find(&bills)
	if err := result.Error; err != nil {
		return nil, err
	}
	return bills, nil
}

func (b *billRepository) Get(id string) (*model.Bill, error) {
	var bill model.Bill	
	result := b.db.Preload("Farmer").First(&bill, "id = ?", id)
	if err := result.Error; err != nil {
		return nil, err
	}
	return &bill, nil
}

func (b *billRepository) Paging(requestQueryParams dto.RequestQueryParams) ([]model.Bill, dto.Paging, error) {
	paginationQuery, orderQuery := pagingValidate(requestQueryParams)
	var bills []model.Bill
	result := b.db.Order(orderQuery).Limit(paginationQuery.Take).Offset(paginationQuery.Skip).Find(&bills).Error
	if result != nil {
		return nil, dto.Paging{}, result
	}

	var totalRows int64
	result = b.db.Model(&model.Bill{}).Count(&totalRows).Error
	if result != nil {
		return nil, dto.Paging{}, result
	}

	return bills, common.Paginate(paginationQuery.Page, paginationQuery.Take, int(totalRows)), nil
}

func (b *billRepository) Delete(id string) error {
	return b.db.Delete(&model.Bill{}, "id=?", id).Error
}

func (b *billRepository) Search(by map[string]string) ([]model.Bill, error) {
	var bills []model.Bill
	var startDate, endDate string
	switch {
	case by["month"] != "" && by["year"] != "":
		startDate = fmt.Sprintf("01-%s-%s", by["month"], by["year"])
		endDate = fmt.Sprintf("31-%s-%s", by["month"], by["year"])
		
	case by["startDate"] != "" && by["endDate"] != "":
		startDate = by["startDate"]
		endDate = by["endDate"]
	default:
		return b.List()
	}
	result := b.db.Where("date_trunc('day', date) between ? and ?", startDate,endDate).Find(&bills)
	if err := result.Error; err != nil {
		return bills, err
	}
	return bills, nil
}

func NewBillRepository(db *gorm.DB) BillRepository {
	return &billRepository{db: db}
}
