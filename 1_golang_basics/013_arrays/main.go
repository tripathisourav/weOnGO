package main

import "fmt"

func main() {
	// fixed and can not grow -> imp
	var marks [3]int

	marks[0] = 10
	marks[1] = 20
	marks[2] = 50

	fmt.Println(marks)

	// array literal
	res := [5]int{2, 3, 4, 5, 6}
	res[0] = 100

	fmt.Println(len(res), res)
	// go run ./013_arrays

	var names [4]string
	names[0] = "sorv"
	names[1] = "john"
	names[2] = "walker"
	names[3] = "bucky"
	fmt.Println(names)
}
