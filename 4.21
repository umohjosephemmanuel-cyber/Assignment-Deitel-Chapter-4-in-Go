package main

import "fmt"

func main() {
    var counter int
    var number int
    var largest int

    fmt.Println("Enter 10 numbers:")

    for counter = 1; counter <= 10; counter++ {
        fmt.Printf("Enter number %d: ", counter)
        fmt.Scan(&number)

        if counter == 1 {
            // First number is the largest so far
            largest = number
        } else {
            if number > largest {
                largest = number
            }
        }
    }

    fmt.Println("The largest number is:", largest)
}

