package main

import (
	"fmt"
	"log"
	"sync"

	"coffee-sim/shop"
)

func main() {
	s := shop.NewShop("Roast & Run", 2)
	s.StartBaristas(2)

	requests := []struct {
		customer string
		drink    shop.DrinkType
	}{
		{"Maya", shop.Latte},
		{"Liam", shop.Espresso},
		{"Priya", shop.ColdBrew},
		{"", shop.Latte},
		{"Noah", shop.Espresso},
		{"Zara", shop.ColdBrew},
	}

	var submitWG sync.WaitGroup
	for i, req := range requests {
		submitWG.Add(1)
		go func() {
			defer submitWG.Done()
			order, err := shop.NewOrder(i+1, req.customer, req.drink)
			if err != nil {
				log.Printf("skipping invalid order: %v", err)
				return
			}
			s.SubmitOrder(order)
		}()
	}

	submitWG.Wait()
	s.CloseAndWait()

	fmt.Printf("\n=== %s Summary ===\n", s.Name)
	fmt.Printf("Orders completed: %d\n", len(s.Completed))
	fmt.Printf("Total revenue:    $%.2f\n", s.TotalRevenue)
}