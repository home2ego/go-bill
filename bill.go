package main

import (
	"fmt"
	"os"
)

type bill struct {
	name  string
	items map[string]float64
	tip   float64
}

func newBill(name string) bill {
	b := bill{
		name:  name,
		items: map[string]float64{},
		tip:   0,
	}

	return b
}

func (b *bill) format() string {
	fs := "Bill breakdown:\n"
	var total float64 = 0

	// add items
	for k, v := range b.items {
		fs += fmt.Sprintf("%-25v ...€%v\n", k+":", v)
		total += v
	}

	// add tip
	fs += fmt.Sprintf("%-25v ...€%.2f\n", "tip:", b.tip)

	// add total
	fs += fmt.Sprintf("%-25v ...€%.2f\n", "total:", total+b.tip)

	return fs
}

// add an item to the bill
func (b *bill) addItem(name string, price float64) {
	b.items[name] = price
}

// update tip
func (b *bill) updateTip(tip float64) {
	b.tip = tip
}

// save bill
func (b *bill) save() {
	data := []byte(b.format())

	err := os.WriteFile("bills/"+b.name+".txt", data, 0644)
	if err != nil {
		panic(err)
	}
	fmt.Println("Bill saved to file")
}
