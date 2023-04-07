package model

type Fertilizer_Prices struct {
	BaseModel
	FertilizerID string `json:"fertilizerId"`
	Fertilizer Fertilizer `gorm:"foreignKey:FertilizerID" json:"fertilizer"`
	IsActive     bool `gorm:"default:true" json:"isActive"`
	Price        int64  `gorm:"check:price >= 0" json:"price"`
	// BillDetails []BillDetails
}

func (Fertilizer_Prices) TableName() string {
	return "mst_fertilizer_prices"
}
