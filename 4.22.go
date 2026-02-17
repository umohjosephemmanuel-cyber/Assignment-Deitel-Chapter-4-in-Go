package main

import "fmt"

func main() {
    var n int

    // Print table header
    fmt.Println("N\tN^2\tN^3\tN^4")

    for n = 1; n <= 5; n++ {
        square := n * n
        cube := n * n * n
        fourth := n * n * n * n

        fmt.Printf("%d\t%d\t%d\t%d\n", n, square, cube, fourth)
    }
}

