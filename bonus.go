package main

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

const startingBalance = 1000

var (
	balance        int
	approvedChange int64 // net of approved transactions, tracked atomically (always accurate)
	mu             sync.Mutex
)

// deposit adds amount to the balance. Runs as a goroutine.
func deposit(amount int, source string, useMutex bool, wg *sync.WaitGroup) {
	defer wg.Done()
	if useMutex {
		mu.Lock()
		defer mu.Unlock()
	}

	current := balance
	time.Sleep(100 * time.Millisecond) // processing delay
	balance = current + amount
	atomic.AddInt64(&approvedChange, int64(amount))
	fmt.Printf("  [%-14s] DEPOSITED %d. Balance now: %d\n", source, amount, balance)
}

// withdraw subtracts amount from the balance. Runs as a goroutine.
func withdraw(amount int, source string, useMutex bool, wg *sync.WaitGroup) {
	defer wg.Done()
	if useMutex {
		mu.Lock()
		defer mu.Unlock()
	}

	current := balance
	if amount > current {
		fmt.Printf("  [%-14s] DECLINED %d: insufficient funds (balance %d)\n", source, amount, current)
		return
	}
	time.Sleep(100 * time.Millisecond) // processing delay
	balance = current - amount
	atomic.AddInt64(&approvedChange, int64(-amount))
	fmt.Printf("  [%-14s] WITHDREW  %d. Balance now: %d\n", source, amount, balance)
}

func runRound(useMutex bool) {
	balance = startingBalance
	atomic.StoreInt64(&approvedChange, 0)

	var wg sync.WaitGroup
	wg.Add(3)
	go withdraw(700, "Phone Transfer", useMutex, &wg)
	go withdraw(500, "ATM", useMutex, &wg)
	go deposit(300, "Salary Deposit", useMutex, &wg) // third transaction
	wg.Wait()

	correct := startingBalance + int(atomic.LoadInt64(&approvedChange))
	fmt.Printf("  Final balance: %d | Correct balance: %d -> ", balance, correct)
	if balance == correct {
		fmt.Println("CORRECT ✔")
	} else {
		fmt.Printf("INCORRECT ✘ (off by %+d)\n", balance-correct)
	}
}

func runMode(useMutex bool) {
	label := "WITHOUT mutex"
	if useMutex {
		label = "WITH mutex"
	}
	fmt.Printf("\n===== BONUS: deposit + 3 simultaneous transactions, %s =====\n", label)
	fmt.Println("Phone Transfer -700, ATM -500, Salary Deposit +300 | starting balance", startingBalance)
	for round := 1; round <= 3; round++ {
		fmt.Printf("Round %d:\n", round)
		runRound(useMutex)
	}
}

func main() {
	mode := ""
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	switch mode {
	case "nomutex":
		runMode(false)
	case "mutex":
		runMode(true)
	default:
		runMode(false)
		runMode(true)
	}
}
