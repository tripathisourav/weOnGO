package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func SumAndProduct(a int, b int) (int, int) {
	sum := a + b
	product := a * b

	return sum, product
}

func addS(s1 string, s2 string) (string, string, string, string) {
	return s1 + s2, s1 + " " + s2,  s2 + s1 , s2 + " " + s1
}
	

func main() {

	sum1 := add(10, 20)

	s, p := SumAndProduct(6, 5)

	fmt.Println(sum1, s, p)

	// _

	onlySum, _ := SumAndProduct(10, 2)
	fmt.Println(onlySum)

	onlyFirst, _, _, _ := addS("sorv", "tripathi")
	fmt.Println(onlyFirst)

}
