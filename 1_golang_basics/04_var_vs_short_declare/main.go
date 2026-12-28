package main

import (
	"fmt" // fmt is a package that implements formatted I/O with functions analogous to C's printf and scanf
)

func main() {
	var city string
	city = "London"

	var channel = "sorv" // inferred to string
	// string ko define nhi krna pda go automatically infers the type of the variable based on the value assigned to it

	// :=

	subscribers := 5000 // inferred to int

	subscribers = subscribers + 1000

	likes, comments := 100, 30 // inferred to int

	cg := 7.15 // inferred to float64

	fmt.Println(city, channel, subscribers, likes, comments, cg)
}
// go run ./04_var_vs_short_declare