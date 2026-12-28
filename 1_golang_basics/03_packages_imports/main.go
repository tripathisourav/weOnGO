package main

// imports brings external packages into the file that u r working
// where actually u need it

import (
	"fmt"  // fmt is a package that implements formatted I/O with functions analogous to C's printf and scanf
	"math" // math is a package that provides basic constants and mathematical functions
)

func main() {
	// packageName.Functionname -> call a function from a package

	fmt.Println("sqrt(25)", math.Sqrt(25))

}
