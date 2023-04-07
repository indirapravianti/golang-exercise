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
}

type fertilizerUseCase struct {
	repo repository.FertilizerRepository
}

func (f *fertilizerUseCase) Create(newFertilizer model.Fertilizer) error {
	return f.repo.Create(newFertilizer)
}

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

func NewFertilizerUseCase(repo repository.FertilizerRepository) FertilizerUseCase {
	return &fertilizerUseCase{repo: repo}
}
