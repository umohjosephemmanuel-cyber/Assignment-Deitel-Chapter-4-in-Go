package main

import "fmt"

func main() {
    var number int
    var largest, secondLargest int

    fmt.Println("Enter 10 numbers:")

    for i := 1; i <= 10; i++ {
        fmt.Printf("Enter number %d: ", i)
        fmt.Scan(&number)

        if i == 1 {
            largest = number
            secondLargest = number
        } else {
            if number > largest {
                secondLargest = largest
                largest = number
            } else if number > secondLargest {
                secondLargest = number
            }
        }
    }

    fmt.Println("Largest number:", largest)
    fmt.Println("Second largest number:", secondLargest)
}

