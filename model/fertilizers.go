package model

type Fertilizer struct {
	BaseModel
	Name  string `json:"name"`
	Stock int    `gorm:"check:stock >= 0" json:"stock"`
}

func (Fertilizer) TableName() string {
	return "mst_fertilizer"
}
