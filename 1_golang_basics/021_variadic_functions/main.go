package main

import "fmt"

// ... is used to define a variadic function. A variadic function is a function that can take a variable number of arguments. In this case, the sumAll function can take any number of int arguments and will return their sum.
func sumAll(nums ...int) int { // variadic function
	total := 0

	for _, currentValue := range nums {
		total = total + currentValue
	}

	return total
}

func main() {

	sum := sumAll(1, 2, 3, 4, 5)
	fmt.Println(sum)

	values := []int{10, 23}
	// unpacking the slice using ... operator
	fmt.Println(sumAll(values...)) // unpacking the slice
	// fmt.Println(sumAll(values)) sumAll(values) gives error because values has the type []int (a slice of ints), not int. sumAll expects a series of integers like 10, 20, 30 not a slice

	res := func(n int) int {
		return n * 2
	}

	fmt.Println(res(2))

	// IIFE

	res1 := func(a int, b int) int {
		return a + b
	}(5, 10)

	fmt.Println(res1)

}
