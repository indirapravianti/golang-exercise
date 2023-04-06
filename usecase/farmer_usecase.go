package usecase

import (
	"github.com/indirapravianti/model"
	"github.com/indirapravianti/repository"
)

type FarmerUseCase interface {
	BaseUseCase[model.Farmer]
}

type farmerUseCase struct {
	repo repository.FarmerRepository
}

func (f *farmerUseCase) Create(newFarmer model.Farmer) (error) {
	return f.repo.Create(newFarmer)
}

func (f *farmerUseCase) SearchBy(by map[string]interface{}) ([]model.Farmer, error) {
	return f.repo.Search(by)
}

func (f *farmerUseCase) FindAll() ([]model.Farmer, error) {
	return f.repo.List()
}

func (f *farmerUseCase) FindById(id string) (*model.Farmer, error) {
	return f.repo.Get(id)
}

func (f *farmerUseCase) SaveData(payload *model.Farmer) error {
	return f.repo.Update(payload)
}

func (f *farmerUseCase) DeleteData(id string) error {
	return f.repo.Delete(id)
}

func NewFarmerUseCase(repo repository.FarmerRepository) FarmerUseCase {
	return &farmerUseCase{repo: repo}
}
