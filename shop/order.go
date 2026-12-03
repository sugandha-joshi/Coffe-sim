package shop

import (
	"fmt"
	"strings"
)

type DrinkType string

const (
	Espresso DrinkType = "espresso"
	Latte    DrinkType = "latte"
	ColdBrew DrinkType = "cold_brew"
)

type Order struct {
	ID       int
	Customer string
	Drink    DrinkType
	Price    float64
	PrepTime int // in milliseconds
}

func NewOrder(id int, customer string, drink DrinkType) (Order, error) {
	customer = strings.TrimSpace(customer)
	if customer == "" {
		return Order{}, fmt.Errorf("order %d: customer name cannot be empty", id)
	}

	switch drink {
	case Espresso:
		return Order{ID: id, Customer: customer, Drink: drink, Price: 3.50, PrepTime: 120}, nil
	case Latte:
		return Order{ID: id, Customer: customer, Drink: drink, Price: 4.75, PrepTime: 220}, nil
	case ColdBrew:
		return Order{ID: id, Customer: customer, Drink: drink, Price: 4.25, PrepTime: 80}, nil
	default:
		return Order{}, fmt.Errorf("order %d: unknown drink %q", id, drink)
	}
}