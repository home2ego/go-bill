package main

import "fmt"

func main() {
	myBill := newBill("Luna's bill")

	myBill.addItem("soup", 3.99)
	myBill.addItem("salad", 1.29)
	myBill.addItem("cake", 6.49)

	myBill.updateTip(2)

	fmt.Println(myBill.format())
}
