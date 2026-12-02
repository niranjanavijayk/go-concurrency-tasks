// Question 2: Concurrent Bank Account Transactions
// Concepts: structs, methods, goroutines, sync.Mutex, sync.WaitGroup
package main

import (
	"fmt"
	"sync"
	"time"
)

// BankAccount is shared by many goroutines, so the balance is guarded by mu.
type BankAccount struct {
	HolderName string
	Balance    float64
	mu         sync.Mutex
}

// Deposit adds money to the account.
func (a *BankAccount) Deposit(amount float64) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.Balance += amount
	fmt.Printf("DEPOSIT   | Amount: %8.2f | Status: SUCCESS | Balance: %8.2f\n", amount, a.Balance)
}

// Withdraw removes money only when the balance is sufficient.
func (a *BankAccount) Withdraw(amount float64) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if amount > a.Balance {
		fmt.Printf("WITHDRAW  | Amount: %8.2f | Status: FAILED (Insufficient balance) | Balance: %8.2f\n", amount, a.Balance)
		return
	}
	a.Balance -= amount
	fmt.Printf("WITHDRAW  | Amount: %8.2f | Status: SUCCESS | Balance: %8.2f\n", amount, a.Balance)
}

// CheckBalance returns the current balance safely.
func (a *BankAccount) CheckBalance() float64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.Balance
}

func main() {
	account := &BankAccount{HolderName: "Arjun Kumar", Balance: 1000}

	fmt.Println("=== Concurrent Bank Account Transactions ===")
	fmt.Printf("Account Holder  : %s\n", account.HolderName)
	fmt.Printf("Opening Balance : %.2f\n\n", account.CheckBalance())

	// 12 transactions: type + amount
	transactions := []struct {
		kind   string
		amount float64
	}{
		{"deposit", 500},
		{"withdraw", 300},
		{"deposit", 200},
		{"withdraw", 5000}, // always fails: more than the balance can ever reach
		{"deposit", 750},
		{"withdraw", 400},
		{"withdraw", 250},
		{"deposit", 100},
		{"withdraw", 800},
		{"deposit", 300},
		{"withdraw", 9000}, // always fails
		{"withdraw", 150},
	}

	var wg sync.WaitGroup
	for _, t := range transactions {
		wg.Add(1)
		go func(kind string, amount float64) {
			defer wg.Done()
			time.Sleep(50 * time.Millisecond) // simulate bank latency
			if kind == "deposit" {
				account.Deposit(amount)
			} else {
				account.Withdraw(amount)
			}
		}(t.kind, t.amount)
	}

	wg.Wait()

	fmt.Println("\n-----------------------------------------")
	fmt.Printf("Final balance of %s : %.2f\n", account.HolderName, account.CheckBalance())
}
