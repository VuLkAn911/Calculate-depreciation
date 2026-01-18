package main

import (
	"fmt"
)

type Valuable interface {
	CalculateDepreciation(years int) float64
	getIniatialCost() float64
	getID() string
}

type Computer struct {
	ID           string
	InitialCost  float64
	Processer    string
	PurchaseYear int
}

type Vehicle struct {
	ID          string
	InitialCost float64
	Brand       string
	Mileage     int
}

func (i Computer) CalculateDepreciation(years int) float64 {
	return i.InitialCost - (i.InitialCost * 0.1 * float64(years))
}

func (i Vehicle) CalculateDepreciation(years int) float64 {
	return i.InitialCost - (i.InitialCost * 0.1 * float64(years))
}

func (i Computer) getIniatialCost() float64 {
	return i.InitialCost
}

func (i Vehicle) getIniatialCost() float64 {
	return i.InitialCost
}

func (i Computer) getID() string {
	return i.ID
}

func (i Vehicle) getID() string {
	return i.ID
}

func main() {
	assetRegistry := make(map[string]Valuable)

	Scouter := Vehicle{ID: "V001", InitialCost: 15000, Brand: "Honda", Mileage: 50000}
	Macbook := Computer{ID: "C001", InitialCost: 5000, Processer: "Intel i7", PurchaseYear: 2020}
	assetRegistry[Scouter.ID] = Scouter
	assetRegistry[Macbook.ID] = Macbook

	for _, asset := range assetRegistry {
		depricated := asset.CalculateDepreciation(3)
		fmt.Printf("ID:%s, Начальная стоимость %f после 3 лет эксплуатации:%f", asset.getID(), asset.getIniatialCost(), depricated)

	}

}
