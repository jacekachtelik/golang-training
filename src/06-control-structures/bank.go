package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const accountBalanceFile = "balance.txt"

func writeBalanceToFile(balance float64) {
	
	balanceTextValue := fmt.Sprintf("%.2f", balance)
	os.WriteFile(accountBalanceFile, []byte(balanceTextValue), 0644)
}

func readBalanceFromFile() (float64, error) {
	data, err := os.ReadFile(accountBalanceFile)
	if err != nil {
		return 0.0, errors.New("Failed to find balance file.")
	}

	balanceTextValue := string(data)
	//  balance, _ := strconv.ParseFloat(balanceTextValue, 64) // _ oznacza zmienną ignorowaną
	balance, err := strconv.ParseFloat(balanceTextValue, 64)

	if err != nil {
		return 0.0, errors.New("Failed to parse balance value.")
	}

	return balance, nil
}

func main() {

	var accountBalance, err = readBalanceFromFile()

	if err != nil {
		fmt.Println("ERROR")
		fmt.Println(err)
		fmt.Println("--------")
		// return
		// panic("Can't continue, sorry.") // 
	}

	fmt.Println("Welcome to Go Bank!")

	// for i := 0; i < 2; i++ {
	for { // Nieskończona pętla

		
		fmt.Println("What od you want to do?")
		fmt.Println("1. Check balance")
		fmt.Println("2. Deposit funds")
		fmt.Println("3. Withdraw Funds")
		fmt.Println("4. Exit")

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
				writeBalanceToFile(accountBalance)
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
				writeBalanceToFile(accountBalance)
				fmt.Printf("Successfully withdrew %.2f PLN. New balance: %.2f PLN\n", withdrawAmount, accountBalance)
			case 4:
				fmt.Println("Thank you for using Go Bank. Goodbye!")
				return
			default:
				fmt.Println("Invalid choice. Please select a valid option (1-4).")
				continue
		}

		// if choice == 1 {

		// 	fmt.Printf("Your balance is: %.2f PLN\n", accountBalance)
			
		// } else if choice == 2 {

		// 	var depositAmount float64
		// 	fmt.Print("Enter amount to deposit (PLN): ")
		// 	fmt.Scan(&depositAmount)

		// 	if depositAmount <= 0 {
		// 		fmt.Println("Deposit amount must be greater than zero!")
		// 		continue
		// 	}

		// 	accountBalance += depositAmount
		// 	fmt.Printf("Successfully deposited %.2f PLN. New balance: %.2f PLN\n", depositAmount, accountBalance)

		// } else if choice == 3 {

		// 	var withdrawAmount float64
		// 	fmt.Print("Enter amount to withdraw (PLN): ")
		// 	fmt.Scan(&withdrawAmount)

		// 	if withdrawAmount <= 0 {
		// 		fmt.Println("Withdrawal amount must be greater than zero!")
		// 		continue
		// 	}

		// 	if withdrawAmount > accountBalance {
		// 		fmt.Println("Insufficient funds!")
		// 		// return
		// 		continue
		// 	}

		// 	accountBalance -= withdrawAmount
		// 	fmt.Printf("Successfully withdrew %.2f PLN. New balance: %.2f PLN\n", withdrawAmount, accountBalance)

		// } else if choice == 4 {
			
		// 	fmt.Println("Thank you for using Go Bank. Goodbye!")
		// 	return

		// } else {

		// 	fmt.Println("Invalid choice. Please select a valid option (1-4).")
		// 	// return
		// 	break

		// }
	}
	

	// fmt.Println("Thank you for choosing our bank")
}