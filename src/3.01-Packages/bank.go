package main

import (
	"fmt"

	"example.com/bank/fileops"           // Import the fileops package
	"github.com/Pallinder/go-randomdata" // Third-party package for generating random data
)

const accountBalanceFile = "balance.txt"

func main() {

	var accountBalance, err = fileops.ReadFloatFromFile(accountBalanceFile)

	if err != nil {
		fmt.Println("ERROR")
		fmt.Println(err)
		fmt.Println("--------")
		// return
		// panic("Can't continue, sorry.") // 
	}

	fmt.Println("Welcome to Go Bank!")
	fmt.Println("Reach us 24/7 at:", randomdata.PhoneNumber()) // Using the third-party package to generate a random phone number

	// for i := 0; i < 2; i++ {
	for { // Nieskończona pętla

		presentOptions()

		var choice int
		fmt.Print("Enter your choice (1-4): ")
		fmt.Scan(&choice)

		fmt.Println("Your choice is:", choice)

		// wantCheckBalance := choice == 1

		switch choice {
			case 1:
				fmt.Printf("Your balance is: %.2f PLN\n", accountBalance)
			case 2:
				var depositAmount float64
				fmt.Print("Enter amount to deposit (PLN): ")
				fmt.Scan(&depositAmount)

				if depositAmount <= 0 {
					fmt.Println("Deposit amount must be greater than zero!")
					continue
				}

				accountBalance += depositAmount
				fileops.WriteFloatToFile(accountBalance, accountBalanceFile)
				fmt.Printf("Successfully deposited %.2f PLN. New balance: %.2f PLN\n", depositAmount, accountBalance)
			case 3:
				var withdrawAmount float64
				fmt.Print("Enter amount to withdraw (PLN): ")
				fmt.Scan(&withdrawAmount)

				if withdrawAmount <= 0 {
					fmt.Println("Withdrawal amount must be greater than zero!")
					continue
				}

				if withdrawAmount > accountBalance {
					fmt.Println("Insufficient funds!")
					continue
				}

				accountBalance -= withdrawAmount
				fileops.WriteFloatToFile(accountBalance, accountBalanceFile)
				fmt.Printf("Successfully withdrew %.2f PLN. New balance: %.2f PLN\n", withdrawAmount, accountBalance)
			case 4:
				fmt.Println("Thank you for using Go Bank. Goodbye!")
				return
			default:
				fmt.Println("Invalid choice. Please select a valid option (1-4).")
				continue
		}

	
	}
	
}
