package model

type Fertilizer struct {
	BaseModel
	Name  string
	Stock int `gorm:"check:stock >= 0"`
}

func (Fertilizer) TableName() string {
	return "mst_fertilizer"
}
