package model

type Plant struct {
	BaseModel
	Name string
	Farmers []Farmer `gorm:"many2many:farmers_plants"`
}

func (Plant) TableName() string {
	return "mst_plant"
}
