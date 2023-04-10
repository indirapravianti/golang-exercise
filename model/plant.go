package model

import validation "github.com/go-ozzo/ozzo-validation"

type Plant struct {
	BaseModel
	Name    string   `json:"name"`
	Farmers []Farmer `gorm:"many2many:farmers_plants" json:"farmers,omitempty"`
}

func (Plant) TableName() string {
	return "mst_plant"
}

func (p Plant) Validate() error {
	return validation.ValidateStruct(&p,
		validation.Field(&p.Name, validation.Required, validation.Length(3, 30)),
	)
}
