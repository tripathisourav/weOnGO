package main

import "fmt"

func main() {
	points := map[string]int{
		"a": 10,
		"b": 0, //valid value
	}

	fmt.Println("a", points["a"])
	fmt.Println("b", points["b"])
	fmt.Println("c", points["c"]) // not present key, returns zero value of int type

	valB, okB := points["b"]
	fmt.Println(valB, okB) // okB is true because key "b" is present in the map, even though its value is 0

	valC, okC := points["c"]
	fmt.Println(valC, okC) // okC is false because key "c" is not present in the map, so valC is the zero value of int type (0)

	if val, ok := points["b"]; ok {
		fmt.Println(val, "b is present")
	} else {
		fmt.Println("b key is not present in the map")
	}

	prices := map[string]int{
		"xyz": 500,
		"def": 1800,
	}

	total := 0
	for item, price := range prices {
		fmt.Println(item, price) // prints each key-value pair in the map
		total = total + price
	}

	fmt.Println(total)

	for item := range prices {
		fmt.Println(item, prices[item]) // prints each key and its corresponding value
	}
}
