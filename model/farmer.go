package model

type Farmer struct {
	BaseModel
	Name        string `gorm:"varchar;size:30"`
	Address     string
	PhoneNumber string `gorm:"varchar;size:16"`
	// Bills       []Bill
	Plants      []Plant `gorm:"many2many:farmers_plants"`
}

func (Farmer) TableName() string {
	return "mst_farmer"
}
