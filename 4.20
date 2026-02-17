

package main

import "fmt"

func main() {
	var name string
	var earnings float64
	var tax float64

	for i := 1; i <= 3; i++ {
		fmt.Println("Citizen", i)

		fmt.Print("Enter name: ")
		fmt.Scanln(&name)

		fmt.Print("Enter yearly earnings: ")
		fmt.Scanln(&earnings)

		if earnings <= 30000 {
			tax = earnings * 0.15
		} else {
			tax = earnings * 0.20
		}

		fmt.Println("Name:", name)
		fmt.Println("Total Tax:", tax)
		fmt.Println("--------------------")
	}
}

