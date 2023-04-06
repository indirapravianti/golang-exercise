package repository

type BaseRepository [T any] interface {
		Create (newData T) error
		Search (by map[string]any) ([]T, error)
		List() ([]T, error)
		Get(id string) (*T, error)
		Update (payload *T) error
		Delete(id string) error
}