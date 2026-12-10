package main

import (
	"fmt"
	"sync"
)

// Transaction is a request sent to the processor.
type Transaction struct {
	Amount     int
	Source     string // "ATM", "Phone Transfer", etc.
	CustomerID string
}

// processor is the ONLY goroutine that reads or writes the ledger.
func processor(transactions <-chan Transaction, customerBalances map[string]int, bankBalance *int, done chan<- bool) {
	for tx := range transactions {
		if tx.Amount > customerBalances[tx.CustomerID] {
			fmt.Printf("REJECTED  | %-14s | customer %s | amount %d | insufficient funds (balance %d)\n",
				tx.Source, tx.CustomerID, tx.Amount, customerBalances[tx.CustomerID])
			continue
		}

		// Double entry
		customerBalances[tx.CustomerID] -= tx.Amount // customerBalance -= amount
		*bankBalance += tx.Amount                    // bankBalance += amount

		fmt.Printf("CONFIRMED | %-14s | customer %s | amount %d | customer balance %d | bank balance %d\n",
			tx.Source, tx.CustomerID, tx.Amount, customerBalances[tx.CustomerID], *bankBalance)
	}
	done <- true
}

func main() {
	fmt.Println("===== CHANNELS: single transaction processor (double-entry ledger) =====")

	customerBalances := map[string]int{"C001": 1000}
	bankBalance := 0
	fmt.Printf("Starting: customer C001 = %d, bank = %d\n", customerBalances["C001"], bankBalance)

	transactions := make(chan Transaction)
	done := make(chan bool)
	go processor(transactions, customerBalances, &bankBalance, done)

	requests := []Transaction{
		{Amount: 700, Source: "Phone Transfer", CustomerID: "C001"},
		{Amount: 500, Source: "ATM", CustomerID: "C001"},
	}

	var wg sync.WaitGroup
	for _, tx := range requests {
		wg.Add(1)
		go func(tx Transaction) { // each transaction is its own goroutine...
			defer wg.Done()
			fmt.Printf("SENT      | %-14s | customer %s | amount %d\n", tx.Source, tx.CustomerID, tx.Amount)
			transactions <- tx // ...but it only SENDS a request
		}(tx)
	}

	wg.Wait()           // all requests sent
	close(transactions) // no more requests
	<-done              // processor finished

	fmt.Println("--------------------------------------------")
	fmt.Printf("Final: customer C001 = %d | bank = %d | total = %d\n",
		customerBalances["C001"], bankBalance, customerBalances["C001"]+bankBalance)
	fmt.Println("Ledger balanced: customer + bank always equals 1000 ✔")
}
