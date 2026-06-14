package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func (u User) Display() {
	fmt.Printf("Name: %s, Age:%d \n", u.Name, u.Age)
}
func main() {

	P1 := User{Name: "Gundu", Age: 2}
	P2 := User{Name: "Shreya", Age: 25}
	P1.Display()
	P2.Display()

}
