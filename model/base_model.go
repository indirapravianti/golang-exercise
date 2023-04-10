package model

import (
	"time"
)

type BaseModel struct {
	ID        string `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	CreatedAt time.Time
	UpdatedAt time.Time
	CreatedBy string `gorm:"default:indira"`
	UpdatedBy string `gorm:"default:indira"`
}
