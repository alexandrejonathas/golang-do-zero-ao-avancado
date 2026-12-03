package exercicios

import (
	"fmt"
	"time"
)

type GroceryPurchase struct {
	MarketName string
	Date time.Time
	Items *[]GroceryItem
}

func (gp GroceryPurchase) TotalAmount() float64 {
	total := 0.0
	for _, item := range *gp.Items {
		total += item.Quantity * item.UnitPrice
	}
	return total
}

type GroceryItem struct {
	ProductName string
	Quantity float64
	UnitPrice float64
}

func NewGroceryPurchase(marketName string, date time.Time, items *[]GroceryItem) *GroceryPurchase {
	return &GroceryPurchase{
		MarketName: marketName,
		Date: date,
		Items: items,
	}
}

func NewGroceryItem(productName string, quantity float64, unitPrice float64) *GroceryItem {
	return &GroceryItem{
		ProductName: productName,
		Quantity: quantity,
		UnitPrice: unitPrice,
	}
}


func RunMarket() {

	items := []GroceryItem{
		*NewGroceryItem("Café", 3.0, 23.9),
		*NewGroceryItem("Leite em caixa", 10.0, 5.45),
	}

	groceryPurchase := NewGroceryPurchase("Atacadão", time.Date(2026, 12, 03, 0,0,0,0, time.Local), &items)

	fmt.Println("Mercado:", groceryPurchase.MarketName)
	fmt.Println("Data: ", groceryPurchase.Date.Format("02/01/2006"))
	fmt.Printf("Total: %0.2f\n", groceryPurchase.TotalAmount())
}