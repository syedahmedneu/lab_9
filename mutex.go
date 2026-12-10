package main

import (
	"fmt"
	"sync"
	"time"
)

const startingBalance = 1000

var (
	balance       = startingBalance
	totalApproved = 0
	mu            sync.Mutex // protects balance and totalApproved
)

func withdraw(amount int, source string, wg *sync.WaitGroup) {
	defer wg.Done() // tell the WaitGroup this goroutine is finished

	mu.Lock()         // only one goroutine at a time past this point
	defer mu.Unlock() // released when the function returns

	current := balance
	fmt.Printf("[%s] sees balance %d, wants to withdraw %d\n", source, current, amount)

	if amount > current {
		fmt.Printf("[%s] DECLINED: insufficient funds\n", source)
		return
	}

	time.Sleep(100 * time.Millisecond) // same delay as before; the other goroutine waits at mu.Lock()

	balance = current - amount
	totalApproved += amount
	fmt.Printf("[%s] APPROVED %d. Balance now: %d\n", source, amount, balance)
}

func main() {
	fmt.Println("===== GOROUTINES WITH sync.Mutex + sync.WaitGroup =====")
	fmt.Println("Starting balance:", balance)

	var wg sync.WaitGroup
	wg.Add(2)
	go withdraw(700, "Phone Transfer", &wg)
	go withdraw(500, "ATM", &wg)
	wg.Wait() // blocks until both goroutines call wg.Done()

	correct := startingBalance - totalApproved

	fmt.Println("--------------------------------------------")
	fmt.Printf("Total approved withdrawals: %d (account had %d)\n", totalApproved, startingBalance)
	fmt.Printf("Final balance shown:  %d\n", balance)
	fmt.Printf("Correct balance:      %d\n", correct)
	if balance == correct {
		fmt.Println("RESULT: CORRECT BALANCE ✔")
	} else {
		fmt.Println("RESULT: INCORRECT ✘")
	}
}
