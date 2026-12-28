package main

import "fmt"

func main() {
	// slices are most common collection type
	// dynamic and can grow
	// []type{...}

	results := []string{"sorv", "john"}
	fmt.Println(results, results[0], results[len(results)-1])

	results[1] = "walker"
	fmt.Println(results)

	var nums []int

	nums = append(nums, 10)
	nums = append(nums, 20, 30)

	fmt.Println(nums)

}
// go run ./014_slice_literals
