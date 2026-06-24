package main

import (
	"fmt"
	"math"
)

const inflationRate float64 = 2.5 // Stała inflacja na poziomie 2,5%

func main() {

	var investmentAmount float64
	var annualInterestRate float64
	// var years float64 = 10
	var years float64

	// investmentAmount = 1500.0 // Przypisanie nowej wartości do istniejącej zmiennej

	fmt.Print("Enter the investment amount (PLN): ")
	fmt.Scan(&investmentAmount) // Wczytanie wartości inwestycji od użytkownika z konsoli

	fmt.Print("Enter the annual interest rate (percentage): ")
	fmt.Scan(&annualInterestRate) // Wczytanie wartości oprocentowania od użytkownika z konsoli

	fmt.Print("Enter the number of years: ")
	fmt.Scan(&years) // Wczytanie wartości lat od użytkownika z konsoli

	// var investmentAmount, annualInterestRate, years float64 = 1000.0, 5.5, 10 // Sposób z wieloma deklaracjami w jednej linii z typami zmiennych na końcu

	// investmentAmount, annualInterestRate, years := 1000.0, 5.5, 10.0 // Sposób z wieloma deklaracjami w jednej linii bez typów zmiennych na końcu

	// futureValue := investmentAmount * math.Pow(1+annualInterestRate/100, float64(years)) // Pierwszy sposób na obliczenie wartości przyszłej
	// var futureValue = investmentAmount * math.Pow(1+annualInterestRate/100, float64(years)) // Sposób z użyciem var
	futureValue := investmentAmount * math.Pow(1 + annualInterestRate / 100, years) // Drugi sposób na obliczenie wartości przyszłej. Nie wskazuje typu zmiennej, bo Go sam go wywnioskuje.
	futureRealValue := futureValue / math.Pow(1 + inflationRate / 100, years) // Uwzględnienie inflacji na poziomie 2%
	
	fmt.Printf("Future Value of the Investment: %.2f PLN\n", futureValue)
	fmt.Printf("Future Real Value of the Investment (adjusted for 2,5%% inflation): %.2f PLN\n", futureRealValue)

	// Wartości puste
	/*
	var newAge int64
	var newValue float64
	var newText string
	var choice bool

	fmt.Printf("Age: %d PLN\n", newAge)
	fmt.Printf("Value: %.2f PLN\n", newValue)
	fmt.Printf("Text %s \n", newText)
	fmt.Printf("Choice: %t \n", choice)
	*/

}
