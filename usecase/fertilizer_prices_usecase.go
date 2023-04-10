package usecase

import (
	"fmt"

	"github.com/indirapravianti/model"
	"github.com/indirapravianti/model/dto"
	"github.com/indirapravianti/repository"
)

type FertilizerPriceUseCase interface {
	BaseUseCase[model.Fertilizer_Prices]
	BaseUseCasePaging[model.Fertilizer_Prices]
	// SetInactive(payload *model.Fertilizer_Prices) error
}

type fertilizerPriceUseCase struct {
	repo repository.FertilizerPricesRepository
}

// func (f *fertilizerPriceUseCase) Create(newFertilizerPrice model.Fertilizer_Prices) error {
// 	return f.repo.Create(newFertilizerPrice)
// }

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
	if err := payload.Validate(); err != nil {
		return err
	}

	if payload.ID != "" {
		_, err := f.FindById(payload.ID)
		if err != nil {
			return fmt.Errorf("Fertilizer price with ID %s not found!", payload.ID)
		}
		f.repo.SetInactive(payload.ID)
	}
	
	return f.repo.Update(payload)
}

func (f *fertilizerPriceUseCase) DeleteData(id string) error {
	return f.repo.Delete(id)
}

// func (f *fertilizerPriceUseCase) SetInactive(payload *model.Fertilizer_Prices) error {
// 	return f.repo.SetInactive(payload)
// }

func (f *fertilizerPriceUseCase) Paging(requestQueryParams dto.RequestQueryParams) ([]model.Fertilizer_Prices, dto.Paging, error) {
	if !requestQueryParams.QueryParams.IsSortValid() {
		return nil, dto.Paging{}, fmt.Errorf("invalid sort by: %s", requestQueryParams.QueryParams.Sort)
	}
	return f.repo.Paging(requestQueryParams)
}

func NewFertilizerPricesUseCase(repo repository.FertilizerPricesRepository) FertilizerPriceUseCase {
	return &fertilizerPriceUseCase{repo: repo}
}
