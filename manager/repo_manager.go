package manager

import "github.com/indirapravianti/repository"

type RepositoryManager interface {
	FarmerRepo() repository.FarmerRepository
	PlantRepo() repository.PlantRepository
	FertilizerPricesRepo() repository.FertilizerPricesRepository
	FertilizerRepo() repository.FertilizerRepository
	BillRepo() repository.BillRepository
	BillDetailsRepo() repository.BillDetailsRepository
}

type repositoryManager struct {
	infra InfraManager
}

// BillDetailsRepo implements RepositoryManager
func (r *repositoryManager) BillDetailsRepo() repository.BillDetailsRepository {
	return repository.NewBillDetailsRepository(r.infra.Conn())
}

// BillRepo implements RepositoryManager
func (r *repositoryManager) BillRepo() repository.BillRepository {
	return repository.NewBillRepository(r.infra.Conn())
}

// FarmerRepo implements RepositoryManager
func (r *repositoryManager) FarmerRepo() repository.FarmerRepository {
	return repository.NewFarmerRepository(r.infra.Conn())
}

// FertilizerPricesRepo implements RepositoryManager
func (r *repositoryManager) FertilizerPricesRepo() repository.FertilizerPricesRepository {
	return repository.NewFPRepository(r.infra.Conn())
}

// FertilizerRepo implements RepositoryManager
func (r *repositoryManager) FertilizerRepo() repository.FertilizerRepository {
	return repository.NewFertilizerRepository(r.infra.Conn())
}

// PlantRepo implements RepositoryManager
func (r *repositoryManager) PlantRepo() repository.PlantRepository {
	return repository.NewPlantRepository(r.infra.Conn())
}

func NewRepositoryManager(infra InfraManager) RepositoryManager {
	return &repositoryManager{
		infra: infra,
	}
}
