package model

import (
	"time"
)

type Bill struct {
	BaseModel
	Date        time.Time     `json:"transactionDate"`
	FarmerID    string        `json:"farmerId"`
	Farmer      Farmer        `gorm:"foreignKey:FarmerID" json:"farmer"`
	BillDetails []BillDetails `json:"billDetails,omitempty"`
}

func (Bill) TableName() string {
	return "mst_bill"
}