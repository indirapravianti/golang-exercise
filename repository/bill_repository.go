package repository

import (
	"fmt"

	"github.com/indirapravianti/model"
	"github.com/indirapravianti/model/dto"
	"github.com/indirapravianti/utils/common"
	"gorm.io/gorm"
)

type BillRepository interface {
	Create(newBill *model.Bill) error
	List() ([]model.Bill, error)
	Get(id string) (*model.Bill, error)
	FilterSalesByMonth(timeType string) ([]model.SalesByMonth, error)
	FilterSalesByDay(timeType string) ([]model.SalesByDay, error)
	FilterSalesByYear(timeType string) ([]model.SalesByYear, error)
	BaseRepositoryPaging[model.Bill]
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
	} else {
		fmt.Println("Successfully added new bill")
	}
	return nil
}

func (b *billRepository) List() ([]model.Bill, error) {
	var bills []model.Bill
	result := b.db.Find(&bills)
	if err := result.Error; err != nil {
		return nil, err
	}
	return bills, nil
}

func (b *billRepository) Get(id string) (*model.Bill, error) {
	var farmer model.Bill
	result := b.db.First(&farmer, "id = ?", id)
	if err := result.Error; err != nil {
		return nil, err
	}
	return &farmer, nil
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

func NewBillRepository(db *gorm.DB) BillRepository {
	return &billRepository{db: db}
}
