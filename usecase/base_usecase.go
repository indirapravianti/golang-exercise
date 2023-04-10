package usecase

import "github.com/indirapravianti/model/dto"

type BaseUseCase[T any] interface {
	// Create(newData T) error
	SearchBy(by map[string]interface{}) ([]T, error)
	FindAll() ([]T, error)
	FindById(id string) (*T, error)
	SaveData(payload *T) error
	DeleteData(id string) error
}

type BaseUseCasePaging[T any] interface {
	Paging(requestQueryParams dto.RequestQueryParams) ([]T, dto.Paging, error)
}
