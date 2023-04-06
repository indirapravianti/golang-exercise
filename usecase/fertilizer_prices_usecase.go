package usecase

import (
	"github.com/indirapravianti/model"
	"github.com/indirapravianti/repository"
)

type FertilizerPriceUseCase interface {
	BaseUseCase[model.Fertilizer_Prices]
}

type fertilizerPriceUseCase struct {
	repo repository.FertilizerPricesRepository
}

func (f *fertilizerPriceUseCase) Create(newFertilizerPrice model.Fertilizer_Prices) (error) {
	return f.repo.Create(newFertilizerPrice)
}

func (f *fertilizerPriceUseCase) SearchBy(by map[string]interface{}) ([]model.Fertilizer_Prices, error) {
	return f.repo.Search(by)
}

func (f *fertilizerPriceUseCase) FindAll() ([]model.Fertilizer_Prices, error) {
	return f.repo.List()
}

func (f *fertilizerPriceUseCase) FindById(id string) (*model.Fertilizer_Prices, error) {
	return f.repo.Get(id)
}

func (f *fertilizerPriceUseCase) SaveData(payload *model.Fertilizer_Prices) error {
	return f.repo.Update(payload)
}

func (f *fertilizerPriceUseCase) DeleteData(id string) error {
	return f.repo.Delete(id)
}

func NewFertilizerPricesUseCase(repo repository.FertilizerPricesRepository) FertilizerPriceUseCase {
	return &fertilizerPriceUseCase{repo: repo}
}
