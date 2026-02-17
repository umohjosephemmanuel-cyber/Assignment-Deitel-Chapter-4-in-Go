package main

import (
	"fmt"
)

func main() {
	var miles, gallons int
	var totalMiles, totalGallons int

	for {
		fmt.Print("Enter miles driven (-1 to quit): ")
		fmt.Scan(&miles)

		if miles == -1 {
			break
		}

		fmt.Print("Enter gallons used: ")
		fmt.Scan(&gallons)

		if gallons == 0 {
			fmt.Println("Gallons cannot be zero.")
			continue
		}

		mpg := float64(miles) / float64(gallons)
		fmt.Printf("Miles per gallon for this trip: %.2f\n", mpg)

		totalMiles += miles
		totalGallons += gallons

		combinedMPG := float64(totalMiles) / float64(totalGallons)
		fmt.Printf("Combined miles per gallon: %.2f\n\n", combinedMPG)
	}

	fmt.Println("Program ended.")
}

