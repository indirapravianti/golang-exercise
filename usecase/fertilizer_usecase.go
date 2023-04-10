package usecase

import (
	"fmt"

	"github.com/indirapravianti/model"
	"github.com/indirapravianti/model/dto"
	"github.com/indirapravianti/repository"
)

type FertilizerUseCase interface {
	BaseUseCase[model.Fertilizer]
	BaseUseCasePaging[model.Fertilizer]
	UpdateStock (id string, qty int) error
}

type fertilizerUseCase struct {
	repo repository.FertilizerRepository
}

// func (f *fertilizerUseCase) Create(newFertilizer model.Fertilizer) error {
// 	return f.repo.Create(newFertilizer)
// }

func (f *fertilizerUseCase) SearchBy(by map[string]interface{}) ([]model.Fertilizer, error) {
	return f.repo.Search(by)
}

func (f *fertilizerUseCase) FindAll() ([]model.Fertilizer, error) {
	return f.repo.List()
}

func (f *fertilizerUseCase) FindById(id string) (*model.Fertilizer, error) {
	return f.repo.Get(id)
}

func (f *fertilizerUseCase) SaveData(payload *model.Fertilizer) error {
	if err := payload.Validate(); err != nil {
		return err
	}

	if payload.ID != "" {
		_, err := f.FindById(payload.ID)
		if err != nil {
			return fmt.Errorf("Fertilizer named %s not found!", payload.Name)
		}
	}

	return f.repo.Update(payload)
}

func (f *fertilizerUseCase) DeleteData(id string) error {
	return f.repo.Delete(id)
}

func (f *fertilizerUseCase) Paging(requestQueryParams dto.RequestQueryParams) ([]model.Fertilizer, dto.Paging, error) {
	if !requestQueryParams.QueryParams.IsSortValid() {
		return nil, dto.Paging{}, fmt.Errorf("invalid sort by: %s", requestQueryParams.QueryParams.Sort)
	}
	return f.repo.Paging(requestQueryParams)
}

func (f *fertilizerUseCase) UpdateStock (id string, qty int) error {
	return f.repo.UpdateStock(id, qty)
}


func NewFertilizerUseCase(repo repository.FertilizerRepository) FertilizerUseCase {
	return &fertilizerUseCase{repo: repo}
}
