package main

import "fmt"

func divide(a int, b int) (bob int, sorv int) {
	bob = a / b
	sorv = a + b

	return // named return values are returned automatically
}

func main() {

	q, r := divide(10, 10)
	fmt.Println(q, r)

}

// go run ./020_named_return_values