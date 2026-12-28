package main

import (
	"fmt"
	"strings"
)

func main() {
	firstName := "sorv"
	lastName := "Tripathi"
	fullName := firstName + " " + lastName

	fmt.Println(fullName)

	fmt.Println(strings.ToUpper(fullName))
}

// go run ./05_basic_types_string