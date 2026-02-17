

package main

import "fmt"

func main() {
	var item float64
	var totalSales float64 = 0

	fmt.Println("Enter item prices sold (enter -1 to stop):")

	for {
		fmt.Print("Item price: ")
		fmt.Scanln(&item)

		if item == -1 {
			break
		}

		totalSales += item
	}

	earnings := 200 + (0.09 * totalSales)

	fmt.Println("Total Sales:", totalSales)
	fmt.Println("Total Earnings:", earnings)
}

