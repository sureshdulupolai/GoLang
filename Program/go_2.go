package main

import "fmt"

// we can declare outside of function
const age = 20

// nameOne := "suresh" we can declare outside
var nameOne string = "python" // work

func main2() {
	// constants
	const name = "golang"
	// name = "js" we cannot assign again after declare in const

	fmt.Println(age)
	fmt.Println(nameOne)

	// multiple const grouping
	const (
		port = 5000
		host = "localhost"
	)

	fmt.Println(port)
	fmt.Println(host)
	fmt.Println(port, host)
}
