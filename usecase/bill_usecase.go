package usecase

import (
	"fmt"
	"time"

	"github.com/indirapravianti/model"
	"github.com/indirapravianti/model/dto"
	"github.com/indirapravianti/repository"
)

type BillUseCase interface {
	// BaseUseCase[model.Bill]
	SearchBy(by map[string]string) ([]model.Bill, error)
	FindById(id string) (*model.Bill, error)
	FindAll() ([]model.Bill, error)
	RegisterNewBill(payload *model.Bill) error
	BaseUseCasePaging[model.Bill]
	FilterSalesByDay(timeType string) ([]model.SalesByDay, error)
	FilterSalesByMonth(timeType string) ([]model.SalesByMonth, error)
	FilterSalesByYear(timeType string) ([]model.SalesByYear, error)
	Paging(requestQueryParams dto.RequestQueryParams) ([]model.Bill, dto.Paging, error)
}

type billUseCase struct {
	repo              repository.BillRepository
	farmerUC          FarmerUseCase
	fertilizerPriceUC FertilizerPriceUseCase
	fertilizerUC FertilizerUseCase
}

func (b *billUseCase) FilterSalesByDay(timeType string) ([]model.SalesByDay, error) {
	return b.repo.FilterSalesByDay(timeType)
}

func (b *billUseCase) FilterSalesByMonth(timeType string) ([]model.SalesByMonth, error) {
	return b.repo.FilterSalesByMonth(timeType)
}

func (b *billUseCase) FilterSalesByYear(timeType string) ([]model.SalesByYear, error) {
	return b.repo.FilterSalesByYear(timeType)
}

// func (b *billUseCase) Create(newBill *model.Bill) (error) {
// 	return b.repo.Create(newBill)
// }

func (b *billUseCase) FindAll() ([]model.Bill, error) {
	return b.repo.List()
}

func (b *billUseCase) FindById(id string) (*model.Bill, error) {
	return b.repo.Get(id)
}

func (b *billUseCase) RegisterNewBill(payload *model.Bill) error {

	// find farmer
	farmer, err := b.farmerUC.FindById(payload.FarmerID)
	fmt.Println(farmer)
	if err != nil {
		return err
	}

	// check per object
	for i := range payload.BillDetails {
		item := &payload.BillDetails[i]

		// find fertilizer price
		fertilizerPrice, err := b.fertilizerPriceUC.FindById(item.FertilizerPriceID)
		if err != nil {
			return err
		}

		fertilizer, err := b.fertilizerUC.FindById(fertilizerPrice.FertilizerID)
		if err != nil {
			return err
		}

		// check stock
		if fertilizer.Stock < item.Qty {
			return fmt.Errorf("Stock not enough")
		}

		// deduct stock
		fertilizer.Stock -= item.Qty
		err = b.fertilizerUC.UpdateStock(fertilizer.ID, item.Qty)
		if err != nil {
			return err
		}
	}

	payload.Farmer = *farmer
	payload.Date = time.Now()

	err = b.repo.Create(payload)
	if err != nil {
		return fmt.Errorf("failed to save transaction")
	}

	return nil
}

// func (b *billUseCase) DeleteData(id string) error {
// 	return b.repo.Delete(id)
// }

func (b *billUseCase) Paging(requestQueryParams dto.RequestQueryParams) ([]model.Bill, dto.Paging, error) {
	if !requestQueryParams.QueryParams.IsSortValid() {
		return nil, dto.Paging{}, fmt.Errorf("invalid sort by: %s", requestQueryParams.QueryParams.Sort)
	}
	return b.repo.Paging(requestQueryParams)
}

func (b *billUseCase) SearchBy(by map[string]string) ([]model.Bill, error) {
	return b.repo.Search(by)
}

func NewBillUseCase(repo repository.BillRepository, farmerUC FarmerUseCase, fertilizerPriceUC FertilizerPriceUseCase, fertilizerUC FertilizerUseCase) BillUseCase {
	return &billUseCase{
		repo:              repo,
		farmerUC:          farmerUC,
		fertilizerPriceUC: fertilizerPriceUC,
		fertilizerUC:      fertilizerUC,
	}
}
