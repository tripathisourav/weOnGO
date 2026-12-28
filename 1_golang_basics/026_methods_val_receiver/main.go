package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {

	u := User{Name: "sorv", Age: 21}
	fmt.Println(u.Intro())

}

// val receiver means this method receives a copy of the User
func (u User) Intro() string { // u is a copy of the original User struct, so any modifications made to u inside this method will not affect the original User instance. This is useful when you want to ensure that the original data remains unchanged.

	return fmt.Sprintf("Hi, I am %s", u.Name)
}
