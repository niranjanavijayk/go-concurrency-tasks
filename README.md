# Concurrent Programming in Go

A collection of three console applications that demonstrate Go's concurrency model: goroutines, `sync.WaitGroup`, channels, `sync.Mutex`, structs and methods. Each program simulates a real-world scenario: file processing, banking transactions and order processing.

## Overview

- **Language:** Go 1.21+
- **Dependencies:** none (Go standard library only: `fmt`, `sync`, `sync/atomic`, `time`)
- **Type:** command-line programs

## Concepts Covered

| # | Program | Concepts |
|---|---|---|
| 1 | Concurrent File Processing System | Goroutines, functions, slices, `WaitGroup` |
| 2 | Concurrent Bank Account Transactions | Structs, methods, goroutines, `Mutex`, `WaitGroup` |
| 3 | Concurrent Order Processing System | Goroutines, channels, `Mutex`, `WaitGroup`, structs |

## Folder Structure

```
go-concurrency-tasks/
├── go.mod
├── README.md
├── q1-file-processing/
│   └── main.go
├── q2-bank-account/
│   └── main.go
├── q3-order-processing/
│   └── main.go
└── screenshots/
    ├── q1-output.png
    ├── q2-output.png
    ├── q3-output.png
    └── race-check.png
```

## Prerequisites

- Go 1.21 or later (`go version` to check)

## How to Run

From the project root:

```bash
go run ./q1-file-processing
go run ./q2-bank-account
go run ./q3-order-processing
```

To check for data races :

```bash
go run -race ./q2-bank-account
```

---

## Program 1: Concurrent File Processing System

**Location:** `q1-file-processing/main.go`

### Requirements Checklist

| # | Requirement | Implementation |
|---|---|---|
| 1 | Slice with at least 10 file names | `files` slice with 12 names |
| 2 | `processFile()` accepting a file name | `func processFile(fileName string)` |
| 3 | One goroutine per file | `go func(name string){ ... }(file)` inside a loop |
| 4 | Simulate work with `time.Sleep()` | Sleep of 1–2 seconds per file |
| 5 | Print on start and completion | `[START]` and `[COMPLETE]` messages |
| 6 | Use `sync.WaitGroup` | `Add(1)` before each goroutine, `Done()` via `defer`, `Wait()` in `main` |
| 7 | Display total files processed | Counter printed after `wg.Wait()` |

### How It Works

1. The loop calls `wg.Add(1)` **before** launching each goroutine, so `Wait()` can never return early.
2. Each goroutine receives the file name as an argument, so every goroutine works on its own copy of the loop variable.
3. `defer wg.Done()` guarantees the counter is decremented when the goroutine ends.
4. `wg.Wait()` blocks `main` until all files are finished. No `time.Sleep` guess is used in `main`.
5. The processed counter is updated by many goroutines, so it uses `atomic.AddInt32` to stay race-free.

### Output

![Q1 Output](screenshots/q1-output.png)

Sample output (order differs on every run because the scheduler decides):

```
=== Concurrent File Processing System ===
Files queued: 12

[START]    Processing logo.svg
[START]    Processing data.csv
...
[COMPLETE] Finished   logo.svg
[COMPLETE] Finished   data.csv
...
-----------------------------------------
Total files processed : 12
Total time taken      : 2.0s (sequentially this would take ~19s)
```

All 12 files finish in about 2 seconds instead of about 19 seconds sequentially.

---

## Program 2: Concurrent Bank Account Transactions

**Location:** `q2-bank-account/main.go`

### Requirements Checklist

| # | Requirement | Implementation |
|---|---|---|
| 1 | `BankAccount` struct with holder name and balance | `HolderName`, `Balance` (plus the mutex `mu`) |
| 2 | Deposit, Withdraw, Check balance | Methods `Deposit()`, `Withdraw()`, `CheckBalance()` |
| 3 | At least 10 goroutines | 12 concurrent transactions |
| 4 | Protect balance with `sync.Mutex` | `Lock()` / `defer Unlock()` in every method |
| 5 | Block withdrawals when funds are insufficient | `if amount > a.Balance` returns without changing the balance |
| 6 | Print each transaction with amount and status | `SUCCESS` or `FAILED (Insufficient balance)` |
| 7 | Display final balance | Printed after `wg.Wait()` |

### How It Works

1. The account is shared by 12 goroutines, so the balance is a **critical section** protected by a `sync.Mutex`.
2. Methods use a pointer receiver (`*BankAccount`) so all goroutines operate on the same account and the same mutex.
3. `Withdraw` checks the balance and updates it inside one lock, so two withdrawals can never both pass the check against the same money.
4. Two withdrawals (5000 and 9000) are deliberately larger than any possible balance, so the failure path is always demonstrated.
5. Printing happens inside the lock, so each line shows a consistent balance.

### Output

![Q2 Output](screenshots/q2-output.png)

Sample output (opening balance 1000.00):

```
=== Concurrent Bank Account Transactions ===
Account Holder  : Arjun Kumar
Opening Balance : 1000.00

WITHDRAW  | Amount:  9000.00 | Status: FAILED (Insufficient balance) | Balance:  1000.00
WITHDRAW  | Amount:  5000.00 | Status: FAILED (Insufficient balance) | Balance:  1000.00
DEPOSIT   | Amount:   500.00 | Status: SUCCESS | Balance:  1500.00
...
-----------------------------------------
Final balance of Arjun Kumar : 950.00
```

**Verification:** Deposits total 1850, successful withdrawals total 1900 (300 + 400 + 250 + 800 + 150), so 1000 + 1850 − 1900 = **950**. The final balance is the same on every run, while the order of transactions changes.

### Race Detector Check

```bash
go run -race ./q2-bank-account
```

![Race Check](screenshots/race-check.png)

No `WARNING: DATA RACE` is reported, confirming the mutex protects the balance.

---

## Program 3: Concurrent Order Processing System

**Location:** `q3-order-processing/main.go`

### Requirements Checklist

| # | Requirement | Implementation |
|---|---|---|
| 1 | `Order` struct (ID, customer, product, quantity, status) | `Order{ID, Customer, Product, Quantity, Status}` |
| 2 | At least 15 sample orders | 15 orders in the `orders` slice |
| 3 | Process orders concurrently | One goroutine per order: `go processOrder(...)` |
| 4 | Four stages | Received → Payment processing → Confirmation → Completed |
| 5 | Channels for results | `chan OrderResult` carries each outcome back to `main` |
| 6 | `WaitGroup` | `Add(1)` per order, `defer Done()`, `Wait()` |
| 7 | Shared counter for completed orders | `CompletedCounter` struct |
| 8 | `Mutex` for the counter | `Increment()` and `Value()` lock the mutex |
| 9 | Final summary | Total, successful, failed, total completed |

### How It Works

1. Each order runs through the four stages in its own goroutine, with `time.Sleep` simulating the work in each stage.
2. To show the failure path, every 4th order (IDs 4, 8, 12) has its payment declined and stops after stage 2.
3. Each goroutine sends an `OrderResult` (the order, success flag, reason) into a **buffered channel**, so no goroutine blocks while sending.
4. A small helper goroutine calls `wg.Wait()` and then `close(results)`. This lets `main` read results with `for r := range results` and exit the loop when everything is done. Only the sender side closes the channel, and only once.
5. `CompletedCounter` is incremented by all 15 goroutines, so its `count` is protected by a `sync.Mutex`.
6. In the summary, **Total completed orders** is the shared counter value: the number of orders that finished processing (successfully or not). It equals Successful + Failed, which cross-checks the channel results against the mutex-protected counter.

### Output

![Q3 Output](screenshots/q3-output.png)

Sample summary (stage logs vary in order between runs):

```
=========== ORDER SUMMARY ===========
Total orders            : 15
Successful orders       : 12
Failed orders           : 3
Total completed orders  : 15 (finished processing)

Failed order details:
  Order #04 (Sneha - Monitor x2): Payment declined
  Order #08 (Divya - Webcam x2): Payment declined
  Order #12 (Lakshmi - Speaker x1): Payment declined
=====================================
```

---

## Key Takeaways

| Concept | Where it was used | Why |
|---|---|---|
| `go` keyword | All three programs | Run work concurrently |
| `sync.WaitGroup` | All three programs | Wait for goroutines instead of guessing with `time.Sleep` |
| `sync.Mutex` | Q2 balance, Q3 counter | Prevent data races on shared state |
| Channels | Q3 results | Pass data between goroutines safely |
| Pointer receivers | Q2, Q3 | Share one mutex and one object between goroutines |
| `go run -race` | Q2 | Automatically detect data races |
