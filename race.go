package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

const startingBalance = 1000

var balance = startingBalance
var totalApproved int64 // tracked atomically so this number is always accurate

func withdraw(amount int, source string) {
	current := balance // READ
	fmt.Printf("[%s] sees balance %d, wants to withdraw %d\n", source, current, amount)

	if amount > current {
		fmt.Printf("[%s] DECLINED: insufficient funds\n", source)
		return
	}

	time.Sleep(100 * time.Millisecond) // processing delay: the other goroutine reads the SAME old balance

	balance = current - amount // WRITE (overwrites the other goroutine's update)
	atomic.AddInt64(&totalApproved, int64(amount))
	fmt.Printf("[%s] APPROVED %d. Balance now: %d\n", source, amount, balance)
}

func main() {
	fmt.Println("===== RACE CONDITION: goroutines WITHOUT mutex =====")
	fmt.Println("Starting balance:", balance)

	go withdraw(700, "Phone Transfer")
	go withdraw(500, "ATM")

	time.Sleep(500 * time.Millisecond) // no WaitGroup: just sleep and hope they finished

	approved := int(atomic.LoadInt64(&totalApproved))
	correct := startingBalance - approved

	fmt.Println("--------------------------------------------")
	fmt.Printf("Total approved withdrawals: %d (account only had %d)\n", approved, startingBalance)
	fmt.Printf("Final balance shown:  %d\n", balance)
	fmt.Printf("Correct balance:      %d\n", correct)
	if balance != correct {
		fmt.Println("RESULT: INCORRECT BALANCE ✘ — race condition!")
	} else {
		fmt.Println("RESULT: correct this time (run again to see the race)")
	}
}
