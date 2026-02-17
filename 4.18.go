package main

import (
	"fmt"
)

func main() {
	var accountNumber int

	for {
		fmt.Print("Enter account number (-1 to quit): ")
		fmt.Scan(&accountNumber)

		if accountNumber == -1 {
			break
		}

		var beginningBalance, charges, credits, creditLimit int

		fmt.Print("Enter beginning balance: ")
		fmt.Scan(&beginningBalance)

		fmt.Print("Enter total charges: ")
		fmt.Scan(&charges)

		fmt.Print("Enter total credits: ")
		fmt.Scan(&credits)

		fmt.Print("Enter credit limit: ")
		fmt.Scan(&creditLimit)

		newBalance := beginningBalance + charges - credits

		fmt.Printf("New balance: %d\n", newBalance)

		if newBalance > creditLimit {
			fmt.Println("Credit limit exceeded")
		}

		fmt.Println()
	}

	fmt.Println("Program ended.")
}

