package model

type Farmer struct {
	BaseModel
	Name        string `gorm:"varchar;size:30" json:"name"`
	Address     string	`json:"address"`
	PhoneNumber string `gorm:"varchar;size:16" json:"phoneNumber"`
	// Bills       []Bill
	Plants      []Plant `gorm:"many2many:farmers_plants" json:"plants,omitempty"`
}

func (Farmer) TableName() string {
	return "mst_farmer"
}
