package model

import "time"

type Bill struct {
	BaseModel
	Date     time.Time
	FarmerID string
	Farmer   Farmer `gorm:"foreignKey:FarmerID"`
	BillDetails []BillDetails
}

func (Bill) TableName() string {
	return "mst_bill"
}
