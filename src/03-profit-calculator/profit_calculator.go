package main

import (
	"fmt"
)

func main() {
	var revenue float64
	var expenses float64
	var taxRate int64

	fmt.Print("Enter the total revenue (PLN): ")
	fmt.Scan(&revenue)

	fmt.Print("Enter the total expenses (PLN): ")
	fmt.Scan(&expenses)

	fmt.Print("Enter the tax rate (percentage): ")
	fmt.Scan(&taxRate)

	ebt := revenue - expenses // Earnings Before Tax
	profit := ebt *(1 - float64(taxRate) / 100)	// Earnings After Tax
	ratio := (ebt / profit) 


	fmt.Printf("Gross Profit: %.2f PLN\n", ebt)
	fmt.Printf("Net Profit: %.2f PLN\n", profit)
	fmt.Printf("Ratio: %9.4f\n", ratio)

	formattedGP := fmt.Sprintf("Gross Profit: %.2f PLN\n", ebt)
	formattedNP := fmt.Sprintf("Net Profit: %.2f PLN\n", profit)
	formattedR := fmt.Sprintf("Ratio: %9.4f\n", ratio)

	fmt.Println("----- Summary -----")
	fmt.Print(formattedGP)
	fmt.Print(formattedNP)
	fmt.Print(formattedR)

	fmt.Println("----- Multiline -----")
	fmt.Printf(`
		Gross Profit: %.2f PLN
		Net Profit: %.2f PLN
		Ratio: %9.4f
	`, ebt, profit, ratio)


	
}
