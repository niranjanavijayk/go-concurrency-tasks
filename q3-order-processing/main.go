// Question 3: Concurrent Order Processing System
// Concepts: goroutines, channels, sync.Mutex, sync.WaitGroup, structs
package main

import (
	"fmt"
	"sync"
	"time"
)

// Order represents a single customer order.
type Order struct {
	ID       int
	Customer string
	Product  string
	Quantity int
	Status   string
}

// OrderResult is what each goroutine sends back through the channel.
type OrderResult struct {
	Order   Order
	Success bool
	Reason  string
}

// CompletedCounter is shared by all goroutines, so it is protected by a mutex.
type CompletedCounter struct {
	mu    sync.Mutex
	count int
}

func (c *CompletedCounter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
}

func (c *CompletedCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

// processOrder moves one order through all four stages.
func processOrder(order Order, results chan<- OrderResult, counter *CompletedCounter, wg *sync.WaitGroup) {
	defer wg.Done()

	// Stage 1: Order received
	order.Status = "Received"
	fmt.Printf("Order #%02d | %-8s | Stage 1: Order received\n", order.ID, order.Customer)
	time.Sleep(200 * time.Millisecond)

	// Stage 2: Payment processing
	order.Status = "Payment Processing"
	fmt.Printf("Order #%02d | %-8s | Stage 2: Payment processing\n", order.ID, order.Customer)
	time.Sleep(300 * time.Millisecond)

	// Simulated payment failure: every 4th order (4, 8, 12) is declined.
	if order.ID%4 == 0 {
		order.Status = "Failed"
		fmt.Printf("Order #%02d | %-8s | Payment FAILED - order cancelled\n", order.ID, order.Customer)
		counter.Increment() // processing for this order has finished
		results <- OrderResult{Order: order, Success: false, Reason: "Payment declined"}
		return
	}

	// Stage 3: Order confirmation
	order.Status = "Confirmed"
	fmt.Printf("Order #%02d | %-8s | Stage 3: Order confirmation\n", order.ID, order.Customer)
	time.Sleep(200 * time.Millisecond)

	// Stage 4: Order completed
	order.Status = "Completed"
	fmt.Printf("Order #%02d | %-8s | Stage 4: Order completed\n", order.ID, order.Customer)
	counter.Increment()
	results <- OrderResult{Order: order, Success: true}
}

func main() {
	orders := []Order{
		{1, "Arjun", "Laptop", 1, "New"},
		{2, "Meera", "Headphones", 2, "New"},
		{3, "Rahul", "Keyboard", 1, "New"},
		{4, "Sneha", "Monitor", 2, "New"},
		{5, "Kiran", "Mouse", 3, "New"},
		{6, "Anita", "Smartphone", 1, "New"},
		{7, "Vijay", "Tablet", 1, "New"},
		{8, "Divya", "Webcam", 2, "New"},
		{9, "Suresh", "Charger", 4, "New"},
		{10, "Priya", "Power Bank", 2, "New"},
		{11, "Manoj", "Smartwatch", 1, "New"},
		{12, "Lakshmi", "Speaker", 1, "New"},
		{13, "Hari", "Printer", 1, "New"},
		{14, "Nisha", "Router", 2, "New"},
		{15, "Faizal", "SSD Drive", 3, "New"},
	}

	fmt.Println("=== Concurrent Order Processing System ===")
	fmt.Printf("Orders to process: %d\n\n", len(orders))

	// Buffered channel: goroutines never block while sending results.
	results := make(chan OrderResult, len(orders))
	var counter CompletedCounter
	var wg sync.WaitGroup

	for _, o := range orders {
		wg.Add(1)
		go processOrder(o, results, &counter, &wg)
	}

	// Close the channel once every goroutine is done, so range can finish.
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results from the channel.
	successful, failed := 0, 0
	var failures []OrderResult
	for r := range results {
		if r.Success {
			successful++
		} else {
			failed++
			failures = append(failures, r)
		}
	}

	fmt.Println("\n=========== ORDER SUMMARY ===========")
	fmt.Printf("Total orders            : %d\n", len(orders))
	fmt.Printf("Successful orders       : %d\n", successful)
	fmt.Printf("Failed orders           : %d\n", failed)
	fmt.Printf("Total completed orders  : %d (finished processing)\n", counter.Value())
	if len(failures) > 0 {
		fmt.Println("\nFailed order details:")
		for _, f := range failures {
			fmt.Printf("  Order #%02d (%s - %s x%d): %s\n",
				f.Order.ID, f.Order.Customer, f.Order.Product, f.Order.Quantity, f.Reason)
		}
	}
	fmt.Println("=====================================")
}
