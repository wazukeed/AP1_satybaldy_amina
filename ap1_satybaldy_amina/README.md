# Assignment 1. Library loans in Go

Name: Satybaldy Amina
Group: SE-2517
Repository: https://github.com/wazukeed/AP1_satybaldy_amina

## How to run

Open the project folder with go.mod. Use Go 1.26 or later.

```bash
go run .
go test -v ./...
```

## Design

The catalog package stores books and handles library rules. The main package runs the demonstration and prints the results.

I use a slice to keep books in arrival order and a map to find a book by its ID. The map stores the position of each book in the slice. I use `pos, ok := c.index[id]` to check whether an ID exists. The boolean `ok` is important because position zero is valid. Books returns a copy of the slice to protect the original data.

The Finder interface allows describe to find books using Lookup without depending on the Catalog type.

## Deferred calls

The program defers `fmt.Println("CLOSED")` first and `printSummary(&c)` second. Deferred calls run in reverse order. Their arguments are evaluated when defer is registered. The summary receives a pointer to the catalog and reads its final state when main returns. CLOSED is printed last.

## Additional checks

| Starting state | Request | Expected result | Observed result and final state |
| --- | --- | --- | --- |
| Book 42 has already been returned (LoanDays = 0). | Return(42) | AVAILABLE | AVAILABLE; LoanDays remains 0. |
| Book 7 is on loan for 30 days. | Borrow(7, 31) | INVALID_DAYS | INVALID_DAYS; LoanDays remains 30. |

Both extra checks are included in catalog/extra_test.go.

## Sources and AI assistance

Sources: the assignment brief and supplied starter project. ChatGPT generated an implementation, additional tests, and a draft of this README. The assistant ran the tests and compared the console output with expected.txt using Go 1.23.2 in a temporary compatible module. The original Go 1.26.0 module requirement was restored. The student should repeat the checks using Go 1.26 or later and review the implementation before submission.
