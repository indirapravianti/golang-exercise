package model

type Fertilizer_Prices struct {
	BaseModel
	FertilizerID string
	Fertilizer Fertilizer `gorm:"foreignKey:FertilizerID"`
	IsActive     bool `gorm:"default:true"`
	Price        int64  `gorm:"check:price >= 0"`
	// BillDetails []BillDetails
}

func (Fertilizer_Prices) TableName() string {
	return "mst_fertilizer_prices"
}
