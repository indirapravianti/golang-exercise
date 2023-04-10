package model

type FertilizerRequest struct {
	Name  string `json:"name"`
	Stock int    `json:"stock" gorm:"check:stock >= 0"`
	Price int64    `json:"price" gorm:"check:price > 0"`
}
