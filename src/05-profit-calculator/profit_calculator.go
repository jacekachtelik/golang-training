package main

import (
	"errors"
	"fmt"
	"os"
)

const resultsFile = "results.txt"

func main() {

	revenue, err := getInputFloat("Enter the total revenue (PLN): ")

	if err != nil {
		fmt.Println(err)
		return
	}

	expenses, err := getInputFloat("Enter the total expenses (PLN): ")

	if err != nil {
		fmt.Println(err)
		return
	}

	taxRate, err := getInputInt("Enter the tax rate (percentage): ")

	if err != nil {
		fmt.Println(err)
		return
	}

	ebt, profit, ratio := calculateFinancials(revenue, expenses, taxRate) 

	printSummary(ebt, profit, ratio)
	storeValues(ebt, profit, ratio)
}

/*
 Function to get float64 input from user
 */
func getInputFloat(prompt string) (float64, error) {
	var value float64
	fmt.Print(prompt)
	fmt.Scan(&value)

	if value <= 0 {
		return 0, errors.New("Value must be positive number")
	}

	return value, nil
}

/*
 Function to get int64 input from user
 */
func getInputInt(prompt string) (int64, error) {
	var value int64
	fmt.Print(prompt)
	fmt.Scan(&value)

	if value <= 0 {
		return 0, errors.New("Value must be positive number")
	}

	return value, nil
}

	
/*
 Function to calculate Earnings Before Tax, Earnings After Tax, and Profit Ratio
 */
func calculateFinancials(revenue float64, expenses float64, taxRate int64) (float64, float64, float64) {

	ebt := revenue - expenses
	profit := ebt *(1 - float64(taxRate) / 100)
	ratio := (ebt / profit)

	return ebt, profit, ratio
}

/* 
Function to print the summary of financial calculations
 */
func printSummary(ebt float64, profit float64, ratio float64) {
	fmt.Println("----- Summary -----")
	fmt.Printf("Gross Profit: %.2f PLN\n", ebt)
	fmt.Printf("Net Profit: %.2f PLN\n", profit)
	fmt.Printf("Ratio: %.4f\n", ratio)
}

func storeValues(ebt, profit, ratio float64) {

	results := fmt.Sprintf("Gross Profit: %.2f PLN\nNet Profit: %.2f PLN\nRatio: %.4f\n", ebt, profit, ratio)

	os.WriteFile(resultsFile, []byte(results), 0644)
}