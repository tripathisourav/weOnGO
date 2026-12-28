package main

import "fmt"

func main() {

	values := []int{10, 20, 30, 40, 50}
	fmt.Println(values)

	//make([]T, len, cap)
	scores := make([]int, 0, 5)  

	fmt.Println(scores, len(scores), cap(scores))

	scores = append(scores, 100)
	fmt.Println("after appending 100", scores)

	scores = append(scores, 200, 3000)
	fmt.Println("after appending 200, 3000", scores)

	scores = append(scores, 45, 55)
	fmt.Println("after appending 45, 55", scores)

	// if in case we r excedding capacity, go grows the backing array (usually doubles)
	scores = append(scores, 60)
	fmt.Println("after appending 60", scores, len(scores), cap(scores))  // [100 200 3000 45 55 60] 6 10

	todos := []string{"do youtube", "workout everyday"}

	more := []string{"learn golang"}

	//...
	todos = append(todos, more...)
	fmt.Println(todos)  //[do youtube workout everyday learn golang]

}

// go run ./015_len_and_capacity_of_slice