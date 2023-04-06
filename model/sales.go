package model

import "time"

type SalesByDay struct {
	Day  time.Time `json:"day"`
	Total int       `json:"total"`
}

type SalesByMonth struct {
	Month  time.Time `json:"month"`
	Total int       `json:"total"`
}

type SalesByYear struct {
	Month  time.Time `json:"year"`
	Total int       `json:"total"`
}

