package usecase

import (
	"github.com/indirapravianti/model"
	"github.com/indirapravianti/repository"
)

type BillDetailsUseCase interface {
	Create(newBillDetails *model.BillDetails) error
	FindAll() ([]model.BillDetails, error)
	FindById(id string) (*model.BillDetails, error)
}

type billDetailsUseCase struct {
	repo repository.BillDetailsRepository
}

func (b *billDetailsUseCase) Create(newBillDetails *model.BillDetails) (error) {
	return b.repo.Create(newBillDetails)
}

func (b *billDetailsUseCase) FindAll() ([]model.BillDetails, error) {
	return b.repo.List()
}

func (b *billDetailsUseCase) FindById(id string) (*model.BillDetails, error) {
	return b.repo.Get(id)
}

func NewBillDetailsUseCase(repo repository.BillDetailsRepository)BillDetailsUseCase {
	return &billDetailsUseCase{repo: repo}
}