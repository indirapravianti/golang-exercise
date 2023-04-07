package model

type BillDetails struct {
	BaseModel
	BillID            string `gorm:"foreignKey:BillID" json:"billId"`
	FertilizerPriceID string `gorm:"foreignKey:FertilizerPriceID" json:"fertilizerPriceId"`
	// Bill              Bill              
	// Fertilizer_Prices Fertilizer_Prices 
	Qty               int               `gorm:"check:qty >= 0" json:"qty"`
}

func (BillDetails) TableName() string {
	return "mst_bill_details"
}
