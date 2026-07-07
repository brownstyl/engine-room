package main

import (
    "fmt"
    
)

type Product struct {
    Name string
    Price float64
    Quantity float64
}

type Cart struct {
    items []Product
}

func (c *Cart) CalculateTotal() float64 {
   
    var output float64 = 0.0

    for _, item := range c.items {
		output += item.Price * item.Quantity
	}
	return output
}

    
func main() {
    products := []Product{Product{Name:"mouse", Price:12.4, Quantity:2.4}}

	myCart := Cart{
		items: products,
	}
	totalsale := myCart.CalculateTotal()
    
	fmt.Println("total bill is $", totalsale)
    
}