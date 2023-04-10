package usecase

import (
	"fmt"

	"github.com/indirapravianti/model"
	"github.com/indirapravianti/model/dto"
	"github.com/indirapravianti/repository"
)

type BillDetailsUseCase interface {
	BaseUseCase[model.BillDetails]
	Paging(requestQueryParams dto.RequestQueryParams) ([]model.BillDetails, dto.Paging, error)
}

type billDetailsUseCase struct {
	repo repository.BillDetailsRepository
}

// func (bd *billDetailsUseCase) Create(newBillDetail *model.BillDetails) error {
// 	return bd.repo.Create(newBillDetail)
// }

func (bd *billDetailsUseCase) SearchBy(by map[string]interface{}) ([]model.BillDetails, error) {
	return bd.repo.Search(by)
}

func (bd *billDetailsUseCase) FindAll() ([]model.BillDetails, error) {
	return bd.repo.List()
}

func (bd *billDetailsUseCase) FindById(id string) (*model.BillDetails, error) {
	return bd.repo.Get(id)
}

func (bd *billDetailsUseCase) SaveData(payload *model.BillDetails) error {
	if err := payload.Validate(); err != nil {
		return err
	}

	if payload.ID != "" {
		_, err := bd.FindById(payload.ID)
		if err != nil {
			return fmt.Errorf("Bill detail with ID %s not found!", payload.ID)
		}
	}
	return bd.repo.Update(payload)
}

func (bd *billDetailsUseCase) DeleteData(id string) error {
	return bd.repo.Delete(id)
}

func (bd *billDetailsUseCase) Paging(requestQueryParams dto.RequestQueryParams) ([]model.BillDetails, dto.Paging, error) {
	if !requestQueryParams.QueryParams.IsSortValid() {
		return nil, dto.Paging{}, fmt.Errorf("invalid sort by: %s", requestQueryParams.QueryParams.Sort)
	}
	return bd.repo.Paging(requestQueryParams)
}

func NewBillDetailsUseCase(repo repository.BillDetailsRepository) BillDetailsUseCase {
	return &billDetailsUseCase{repo: repo}
}
