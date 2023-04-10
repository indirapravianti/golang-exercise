package model

import validation "github.com/go-ozzo/ozzo-validation"

type Fertilizer_Prices struct {
	BaseModel
	FertilizerID string     `json:"fertilizerId"`
	Fertilizer   Fertilizer `gorm:"foreignKey:FertilizerID" json:"fertilizer"`
	IsActive     bool       `gorm:"default:true" json:"isActive"`
	Price        int64      `gorm:"check:price >= 0" json:"price"`
	// BillDetails []BillDetails
}

func (Fertilizer_Prices) TableName() string {
	return "mst_fertilizer_prices"
}

func (f Fertilizer_Prices) Validate() error {
	return validation.ValidateStruct(&f,
		validation.Field(&f.FertilizerID, validation.Required),
		validation.Field(&f.IsActive, validation.Required),
		validation.Field(&f.Price, validation.Required, validation.Min(0)),
	)
}
