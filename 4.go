package main

import "fmt"

type Customer struct {
	Name  string
	Phone string
}

type OrderItem struct {
	Name     string
	Price    float64
	Quantity int
}

type Order struct {
	ID       int
	Customer Customer
	Items    []OrderItem
	Status   string
}

func (o *Order) AddItem(name string, price float64, quantity int) {
	item := OrderItem{
		Name:     name,
		Price:    price,
		Quantity: quantity,
	}
	o.Items = append(o.Items, item)
}

func (o *Order) RemoveItem(name string) {
	for i, item := range o.Items {
		if item.Name == name {
			o.Items = append(o.Items[:i], o.Items[i+1:]...)
			return
		}
	}
}

func (o *Order) GetTotal() float64 {
	total := 0.0
	for _, item := range o.Items {
		total += item.Price * float64(item.Quantity)
	}
	return total
}

func (o *Order) ChangeStatus(newStatus string) {
	o.Status = newStatus
}

func main() {
	customer := Customer{
		Name:  "Валера",
		Phone: "1111111111",
	}

	order := Order{
		ID:       1,
		Customer: customer,
		Status:   "новый",
	}

	order.AddItem("телефон", 25000.0, 1)
	order.AddItem("чехол", 1000.0, 1)
	order.AddItem("наушники", 3000.0, 2)

	fmt.Printf("общая сумма: %.2f руб\n", order.GetTotal())

	order.RemoveItem("чехол")

	fmt.Printf("новая сумма: %.2f руб\n", order.GetTotal())

	order.ChangeStatus("в обработке")
}
