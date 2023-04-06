package usecase

import (
	"github.com/indirapravianti/model"
	"github.com/indirapravianti/repository"
)

type PlantUseCase interface {
	BaseUseCase[model.Plant]
}

type plantUseCase struct {
	repo repository.PlantRepository
}

func (p *plantUseCase) Create(newPlant model.Plant) (error) {
	return p.repo.Create(newPlant)
}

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
	return p.repo.Update(payload)
}

func (p *plantUseCase) DeleteData(id string) error {
	return p.repo.Delete(id)
}

func NewPlantUseCase(repo repository.PlantRepository) PlantUseCase {
	return &plantUseCase{repo: repo}
}