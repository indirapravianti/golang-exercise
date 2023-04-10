package repository

import "github.com/indirapravianti/model/dto"

type BaseRepository[T any] interface {
	// Create(newData T) error
	Search(by map[string]any) ([]T, error)
	List() ([]T, error)
	Get(id string) (*T, error)
	Update(payload *T) error
	Delete(id string) error
}

type BaseRepositoryPaging[T any] interface {
	Paging(requestQueryParams dto.RequestQueryParams) ([]T, dto.Paging, error)
}
