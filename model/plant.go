package model

type Plant struct {
	BaseModel
	Name    string   `json:"name"`
	Farmers []Farmer `gorm:"many2many:farmers_plants" json:"farmers,omitempty"`
}

func (Plant) TableName() string {
	return "mst_plant"
}
