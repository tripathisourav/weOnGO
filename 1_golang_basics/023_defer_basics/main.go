package main

import (
	"errors"
	"fmt"
)

func main() {

	// defer resp.body.Close()

	fmt.Println("Case 1: success")
	if err := doWork(true); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println("Case 1: fail early")
	if err := doWork(false); err != nil {
		fmt.Println("error:", err)
	}
}

func doWork(success bool) error {

	// resource related
	// start message -> resource acquired
	// cleanup message -> recource released

	fmt.Println("start: resource acquired")

	// defer will guranntee this runs at the end of this func
	// both the paths
	// - success return
	// errors return - early

	defer fmt.Println("cleanup: resource released")  // defer always runs at the end of the function, regardless of how the function exits (whether it returns normally or due to an error). This ensures that resources are properly released and any necessary cleanup is performed.

	if !success {
		return errors.New("something went wrong. i am returning early")
	}

	fmt.Println("work: doing something imp")
	fmt.Println("work: this work is done")

	return nil
}

// go run ./023_defer_basics