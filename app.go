package main

import "github.com/indirapravianti/delivery"

func main() {
	// RUN ONE OF THESE MAIN FUNCTIONS

	// delivery.Fertilizer()
	// delivery.Farmer()
	// delivery.FertilizerPrices()
	// delivery.Plant()
	// delivery.FertilizerTransaction()
	// delivery.TotalSales()

	delivery.NewServer().Run()
}