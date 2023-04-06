package usecase

import (
	"github.com/indirapravianti/model"
	"github.com/indirapravianti/repository"
)

type FertilizerUseCase interface {
	BaseUseCase[model.Fertilizer]
}

type fertilizerUseCase struct {
	repo repository.FertilizerRepository
}

func (f *fertilizerUseCase) Create(newFertilizer model.Fertilizer) (error) {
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

func NewFertilizerUseCase(repo repository.FertilizerRepository) FertilizerUseCase {
	return &fertilizerUseCase{repo: repo}
}
