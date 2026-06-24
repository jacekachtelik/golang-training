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

	ebt := calculateGrossProfit(revenue, expenses) // Earnings Before Tax
	profit := calculateNetProfit(ebt, taxRate)	// Earnings After Tax
	ratio := calculateProfitRatio(ebt,profit)


	formattedGP := fmt.Sprintf("Gross Profit: %.2f PLN\n", ebt)
	formattedNP := fmt.Sprintf("Net Profit: %.2f PLN\n", profit)
	formattedR := fmt.Sprintf("Ratio: %9.4f\n", ratio)

	outputText("----- Summary -----\n")
	outputText(formattedGP)
	outputText(formattedNP)
	outputText(formattedR)

	outputText("----- One function -----\n")
	ebt2, profit2, ratio2 := calculate(revenue, expenses, taxRate)
	outputText(fmt.Sprintf("Gross Profit: %.2f PLN\n", ebt2))
	outputText(fmt.Sprintf("Net Profit: %.2f PLN\n", profit2))
	outputText(fmt.Sprintf("Ratio: %9.4f\n", ratio2))

	outputText("----- Second function -----\n")
	ebt2, profit2, ratio2 = calculate2(revenue, expenses, taxRate)
	outputText(fmt.Sprintf("Gross Profit: %.2f PLN\n", ebt2))
	outputText(fmt.Sprintf("Net Profit: %.2f PLN\n", profit2))
	outputText(fmt.Sprintf("Ratio: %9.4f\n", ratio2))
}

func outputText(text string) {
	fmt.Print(text)
}

func calculateGrossProfit(revenue float64, expenses float64) float64 {
	return revenue - expenses
}

func calculateNetProfit(ebt float64, taxRate int64) float64 {
	return ebt *(1 - float64(taxRate) / 100)
}

func calculateProfitRatio(ebt float64, profit float64) float64 {
	return (ebt / profit)
}

func calculate(revenue float64, expenses float64, taxRate int64) (float64, float64, float64) {
	ebt := calculateGrossProfit(revenue, expenses)
	profit := calculateNetProfit(ebt, taxRate)
	ratio := calculateProfitRatio(ebt, profit)
	return ebt, profit, ratio
}

/**
 * Another version of the calculate function Niemniej jednak nie jest to zalecany sposób
 * pisania funkcji w Go, ponieważ utrudnia czytelność kodu.
 */
func calculate2(revenue float64, expenses float64, taxRate int64) (ebt float64, profit float64,ratio float64) {
	ebt = calculateGrossProfit(revenue, expenses)
	profit = calculateNetProfit(ebt, taxRate)
	ratio = calculateProfitRatio(ebt, profit)
	return
}