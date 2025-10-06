package main

import "fmt"

type contactInfo struct {
	email   string
	zipCode int
}

type person struct {
	firstName string
	lastName  string
	contactInfo
}

func main() {
	mann := person{
		firstName: "Mann",
		lastName:  "Jaiswal",
		contactInfo: contactInfo{
			email:   "mannjaiswal5@gmail.com",
			zipCode: 85710,
		},
	}

	mann.updateName("Tanishq")
	mann.print()
}

func (pointerToPerson *person) updateName(newFirstName string) {
	(*pointerToPerson).firstName = newFirstName
}

func (p person) print() {
	fmt.Println("%+v", p)
}
