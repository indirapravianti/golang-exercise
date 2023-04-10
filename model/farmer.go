package model

import validation "github.com/go-ozzo/ozzo-validation"

type Farmer struct {
	BaseModel
	Name        string `gorm:"varchar;size:30" json:"name"`
	Address     string `json:"address"`
	PhoneNumber string `gorm:"varchar;size:16" json:"phoneNumber"`
	// Bills       []Bill
	Plants []Plant `gorm:"many2many:farmers_plants" json:"plants,omitempty"`
}

func (Farmer) TableName() string {
	return "mst_farmer"
}

func (f Farmer) Validate() error {
	return validation.ValidateStruct(&f,
		validation.Field(&f.Name, validation.Required, validation.Length(3, 30)),
		validation.Field(&f.Address, validation.Required),
		validation.Field(&f.PhoneNumber, validation.Required),
	)
}
