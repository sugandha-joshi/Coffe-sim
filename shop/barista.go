package shop

import (
	"fmt"
	"sync"
	"time"
)

type Shop struct {
	Name         string
	Orders       chan Order
	Completed    []Order
	TotalRevenue float64
	mu           sync.Mutex
	wg           sync.WaitGroup
}

func NewShop(name string, bufferSize int) *Shop {
	return &Shop{
		Name:      name,
		Orders:    make(chan Order, bufferSize),
		Completed: make([]Order, 0),
	}
}

func (s *Shop) StartBaristas(count int) {
	for i := 1; i <= count; i++ {
		s.wg.Add(1)
		go s.baristaWorker(i)
	}
}

func (s *Shop) baristaWorker(id int) {
	defer s.wg.Done()
	for order := range s.Orders {
		time.Sleep(time.Duration(order.PrepTime) * time.Millisecond)

		s.mu.Lock()
		s.Completed = append(s.Completed, order)
		s.TotalRevenue += order.Price
		s.mu.Unlock()

		fmt.Printf("[Barista %d] Served #%d (%s) to %s ($%.2f)\n",
			id, order.ID, order.Drink, order.Customer, order.Price)
	}
}

func (s *Shop) SubmitOrder(o Order) {
	s.Orders <- o
}

func (s *Shop) CloseAndWait() {
	close(s.Orders)
	s.wg.Wait()
}
