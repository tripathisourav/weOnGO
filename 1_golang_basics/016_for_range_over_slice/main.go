package main

import (
	"fmt"
	"strings"
)

func main() {
	// nums := []int{10, 20, 45, 50, 60}

	// for range
	// total := 0
	// for index, val := range nums {
	// 	fmt.Println("day", index, "nums", val)
	// 	total += val
	// }

	// fmt.Println(total)

	// name := []int{10, 20, 45, 50, 60}
	// ans := ""

	// for _, val := range name {
	// 	ans += " " + fmt.Sprintf("%d ", val) //Strings in Go are immutable. Every time += runs, Go has to allocate a brand-new string in memory, copy the entire old ans into it, and tack on the new number.
	// }

	// var ans strings.Builder

	// for _, val := range name {
	// 	ans.WriteString(fmt.Sprintf("%d ", val)) //How it works: strings.Builder maintains a single growable internal byte buffer ([]byte). Calling WriteString(...) appends directly into that buffer instead of rebuilding the whole string from scratch on every loop iteration. ans.String() converts the buffer into a string once at the end.
	// }
	// fmt.Println(ans.String())

	// for _, val := range name {
	// 	fmt.Fprintf(&ans, "%d", val) // fmt.Fprintf writes formatted output to any io.Writer. Because *strings.Builder implements io.Writer, passing its address (&ans) lets fmt.Fprintf write the formatted integer straight into ans's internal buffer.
	// }
	// fmt.Println(ans.String())

	// fmt.Println(ans)

	// %v for values %d for decimal %s for string %f for float %t for boolean

	// words := []string{"go", "is", "fast"}
	// var ans strings.Builder

	// for _, w := range words {
	// 	ans.WriteByte(' ') // adds a space before each word
	// 	ans.WriteString(w)
	// 	ans.WriteString(" ") // adds a space after each word
	// }
	// fmt.Println(ans.String())

	words := []string{"go", "is", "fast"}
	ans := strings.Join(words, " ")
	fmt.Println(ans)

}

// go run ./016_for_range_over_slice
