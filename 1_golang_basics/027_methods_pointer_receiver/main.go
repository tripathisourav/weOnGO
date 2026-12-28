package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {

	u := User{Name: "srv", Age: 21}
	fmt.Println(u.Age)

	u.Birthday()

	fmt.Println("after", u.Age)
}

func (u *User) Birthday() { // pointer receiver means this method receives a pointer to the User struct, allowing it to modify the original instance. This is useful when you want to change the state of the struct or when the struct is large and you want to avoid copying it.

	u.Age++
	//  no return type because we are modifying the value at the address of u
}
//go run ./027_methods_pointer_receiver