package usecase

import (
	"github.com/indirapravianti/model"
	"github.com/indirapravianti/repository"
)

type BillUseCase interface {
	Create(newBill *model.Bill) error
	FindAll() ([]model.Bill, error)
	FindById(id string) (*model.Bill, error)
	FilterSalesByDay(timeType string) ([]model.SalesByDay, error)
	FilterSalesByMonth(timeType string) ([]model.SalesByMonth, error)
	FilterSalesByYear(timeType string) ([]model.SalesByYear, error)
}

type billUseCase struct {
	repo repository.BillRepository
}

func (b *billUseCase) FilterSalesByDay(timeType string) ([]model.SalesByDay, error) {
	return b.repo.FilterSalesByDay(timeType)
}

func (b *billUseCase) FilterSalesByMonth(timeType string) ([]model.SalesByMonth, error) {
	return b.repo.FilterSalesByMonth(timeType)
}

func (b *billUseCase) FilterSalesByYear(timeType string) ([]model.SalesByYear, error) {
	return b.repo.FilterSalesByYear(timeType)
}

func (b *billUseCase) Create(newBill *model.Bill) (error) {
	return b.repo.Create(newBill)
}

func (b *billUseCase) FindAll() ([]model.Bill, error) {
	return b.repo.List()
}

func (b *billUseCase) FindById(id string) (*model.Bill, error) {
	return b.repo.Get(id)
}

func NewBillUseCase(repo repository.BillRepository) BillUseCase {
	return &billUseCase{repo: repo}
}