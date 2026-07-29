package fileops

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func WriteFloatToFile(value float64, fileName string) {
	
	valueText := fmt.Sprintf("%.2f", value)
	os.WriteFile(fileName, []byte(valueText), 0644)
}

func ReadFloatFromFile(fileName string) (float64, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return 0.0, errors.New("Failed to find file.")
	}

	valueText := string(data)
	//  balance, _ := strconv.ParseFloat(balanceTextValue, 64) // _ oznacza zmienną ignorowaną
	value, err := strconv.ParseFloat(valueText, 64)

	if err != nil {
		return 0.0, errors.New("Failed to parse stored value.")
	}

	return value, nil
}