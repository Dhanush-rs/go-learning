package main

import "fmt"

func main() {
	var age int
	fmt.Println("enter your age:")
	fmt.Scanln(age)

	if age < 18 {
		fmt.Println("you are a minor")
	} else {
		fmt.Println("you are an adult and eligible to vote")
	}

}
