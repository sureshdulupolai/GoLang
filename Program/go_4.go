package main

import (
	"fmt"
	"time"
)

func main4() {
	// if else

	age := 20

	if age >= 18 {
		fmt.Println("Person is An Adult!")
	} else if age <= 0 {
		fmt.Println("Submit a Valid Age!")
	} else {
		fmt.Println("Person is Not an Adult!")
	}

	// logical operator
	var role = "admin"
	var hasPermissions = true

	// || => or, && => and
	if role == "admin" || hasPermissions {
		fmt.Println("Yes!, Permision Granted")
	}

	// direct decalre in for
	if ageOne := 15; ageOne >= 18 {
		fmt.Println("person is an adult", ageOne)
	} else if ageOne >= 12 {
		fmt.Println("person is teenager", ageOne)
	}

	// go does not have ternary operator, use manually if and else

	// -------------------------------------------------------------------------------------------------------

	// switch statement, doesnt need to handle forbreak in switch it handle by her self in golang
	i := 5
	switch i {

	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	default:
		fmt.Println("Default Execute")

	}

	// multiple condition switch
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("It Weekend Day!")
	default:
		fmt.Println("Its Working Day!")
	}

	// type switch
	//interface => any data type value can return as output
	// i.(type) => bring a type, to check type
	whoAmI := func(i interface{}) {
		switch t := i.(type) { // switch i.(type) {
		case int:
			fmt.Println("This is An Integer")
		case string:
			fmt.Println("It is Returning a String")
		case bool:
			fmt.Println("its boolean")
		default:
			fmt.Println("Other", t)
		}
	}

	whoAmI(1)
}
