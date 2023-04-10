package model

import validation "github.com/go-ozzo/ozzo-validation"

type Fertilizer struct {
	BaseModel
	Name  string `json:"name"`
	Stock int    `gorm:"check:stock >= 0" json:"stock"`
}

func (Fertilizer) TableName() string {
	return "mst_fertilizer"
}

func (f Fertilizer) Validate() error {
	return validation.ValidateStruct(&f,
		validation.Field(&f.Name, validation.Required, validation.Length(3, 30)),
		validation.Field(&f.Stock, validation.Required, validation.Min(0)),
	)
}
