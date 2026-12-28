package main

import "fmt"

func main() {
	// map[keyType]valueType
	ages := map[string]int{
		"sorv": 22,
		"arv": 20,
	}

	fmt.Println(ages["sorv"], len(ages))

	// make(map[K]V)

	var scores map[string]int // nil map

	fmt.Println(scores, scores["a"])

	scores = make(map[string]int)

	scores["math"] = 90

	fmt.Println(scores, scores["math"])

	users := map[string]string{
		"u1": "sorv",
		"u2": "arv",
		"u3": "Rahul",
	}

	fmt.Println(users)

	delete(users, "u2")
	delete(users, "u100") // no error

	fmt.Println(users)

}
// go run ./017_map