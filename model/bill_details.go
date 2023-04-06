package model

type BillDetails struct {
	BaseModel
	BillID            string `gorm:"foreignKey:BillID"`
	FertilizerPriceID string `gorm:"foreignKey:FertilizerPriceID"`
	// Bill              Bill              
	// Fertilizer_Prices Fertilizer_Prices 
	Qty               int               `gorm:"check:qty >= 0"`
}

func (BillDetails) TableName() string {
	return "mst_bill_details"
}
