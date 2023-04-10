package manager

import (
	"github.com/indirapravianti/usecase"
)

type UseCaseManager interface {
	// put all repo here
	FarmerUseCase() usecase.FarmerUseCase
	PlantUseCase() usecase.PlantUseCase
	FertilizerPricesUseCase() usecase.FertilizerPriceUseCase
	FertilizerUseCase() usecase.FertilizerUseCase
	BillUseCase() usecase.BillUseCase
	BillDetailsUseCase() usecase.BillDetailsUseCase
}

type useCaseManager struct {
	repoManager RepositoryManager
}

// BillDetailsUseCase implements UseCaseManager
func (u *useCaseManager) BillDetailsUseCase() usecase.BillDetailsUseCase {
	return usecase.NewBillDetailsUseCase(u.repoManager.BillDetailsRepo())
}

// BillUseCase implements UseCaseManager
func (u *useCaseManager) BillUseCase() usecase.BillUseCase {
	return usecase.NewBillUseCase(u.repoManager.BillRepo(), u.FarmerUseCase(), u.FertilizerPricesUseCase(), u.FertilizerUseCase())
}

// FarmerUseCase implements UseCaseManager
func (u *useCaseManager) FarmerUseCase() usecase.FarmerUseCase {
	return usecase.NewFarmerUseCase(u.repoManager.FarmerRepo())
}

// FertilizerPricesUseCase implements UseCaseManager
func (u *useCaseManager) FertilizerPricesUseCase() usecase.FertilizerPriceUseCase {
	return usecase.NewFertilizerPricesUseCase(u.repoManager.FertilizerPricesRepo())
}

// FertilizerUseCase implements UseCaseManager
func (u *useCaseManager) FertilizerUseCase() usecase.FertilizerUseCase {
	return usecase.NewFertilizerUseCase(u.repoManager.FertilizerRepo())
}

// PlantUseCase implements UseCaseManager
func (u *useCaseManager) PlantUseCase() usecase.PlantUseCase {
	return usecase.NewPlantUseCase(u.repoManager.PlantRepo())
}

func NewUseCaseManager(repoManager RepositoryManager) UseCaseManager {
	return &useCaseManager{
		repoManager: repoManager,
	}
}
