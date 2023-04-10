package usecase

import (
	"fmt"

	"github.com/indirapravianti/model"
	"github.com/indirapravianti/model/dto"
	"github.com/indirapravianti/repository"
)

type FarmerUseCase interface {
	BaseUseCase[model.Farmer]
	BaseUseCasePaging[model.Farmer]
}

type farmerUseCase struct {
	repo repository.FarmerRepository
}

// func (f *farmerUseCase) Create(newFarmer model.Farmer) error {
// 	return f.repo.Create(newFarmer)
// }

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
	if err := payload.Validate(); err != nil {
		return err
	}

	if payload.ID != "" {
		_, err := f.FindById(payload.ID)
		if err != nil {
			return fmt.Errorf("Farmer named %s not found!", payload.Name)
		}
	}
	return f.repo.Update(payload)
}

func (f *farmerUseCase) DeleteData(id string) error {
	return f.repo.Delete(id)
}

func (f *farmerUseCase) Paging(requestQueryParams dto.RequestQueryParams) ([]model.Farmer, dto.Paging, error) {
	if !requestQueryParams.QueryParams.IsSortValid() {
		return nil, dto.Paging{}, fmt.Errorf("invalid sort by: %s", requestQueryParams.QueryParams.Sort)
	}
	return f.repo.Paging(requestQueryParams)
}

func NewFarmerUseCase(repo repository.FarmerRepository) FarmerUseCase {
	return &farmerUseCase{repo: repo}
}
