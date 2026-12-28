package main

import "fmt"

func main() {
	const appName = "Go Basics" // do not change const

	// typed constants

	const maxUpload int = 25

	const discountedPrice float64 = 10.3

	fmt.Println(appName, maxUpload, discountedPrice)
}
