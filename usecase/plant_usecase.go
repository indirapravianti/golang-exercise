package usecase

import (
	"fmt"

	"github.com/indirapravianti/model"
	"github.com/indirapravianti/model/dto"
	"github.com/indirapravianti/repository"
)

type PlantUseCase interface {
	BaseUseCase[model.Plant]
	BaseUseCasePaging[model.Plant]
}

type plantUseCase struct {
	repo repository.PlantRepository
}

// func (p *plantUseCase) Create(newPlant model.Plant) error {
// 	return p.repo.Create(newPlant)
// }

func (p *plantUseCase) SearchBy(by map[string]interface{}) ([]model.Plant, error) {
	return p.repo.Search(by)
}

func (p *plantUseCase) FindAll() ([]model.Plant, error) {
	return p.repo.List()
}

func (p *plantUseCase) FindById(id string) (*model.Plant, error) {
	return p.repo.Get(id)
}

func (p *plantUseCase) SaveData(payload *model.Plant) error {
	if err := payload.Validate(); err != nil {
		return err
	}

	if payload.ID != "" {
		_, err := p.FindById(payload.ID)
		if err != nil {
			return fmt.Errorf("Plant named %s not found!", payload.Name)
		}
	}
	
	return p.repo.Update(payload)
}

func (p *plantUseCase) DeleteData(id string) error {
	return p.repo.Delete(id)
}

func (p *plantUseCase) Paging(requestQueryParams dto.RequestQueryParams) ([]model.Plant, dto.Paging, error) {
	if !requestQueryParams.QueryParams.IsSortValid() {
		return nil, dto.Paging{}, fmt.Errorf("invalid sort by: %s", requestQueryParams.QueryParams.Sort)
	}
	return p.repo.Paging(requestQueryParams)
}

func NewPlantUseCase(repo repository.PlantRepository) PlantUseCase {
	return &plantUseCase{repo: repo}
}
