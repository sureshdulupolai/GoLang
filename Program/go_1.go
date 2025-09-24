package main

import "fmt"

func main1() {
	// simple values
	fmt.Println(1 + 1)
	fmt.Println("String")
	fmt.Println(true)
	fmt.Println(false)
	fmt.Println(10.2 + 10.2)
	fmt.Println(10 / 2)

	fmt.Println()
	// variable in golang

	// go lang mai agar koi variable declare kiya hai toh uska use hona chiaye varna delete kardo, aise golang bolta hai.
	// remove un used
	var name string = "golang"
	fmt.Println(name)

	// automatic define in golang, it auto detect the value that inserting into it with here data type
	var nameOne = "suresh"
	fmt.Println(nameOne)

	// shorthand syntax declare in golang, most use on declare and assign value
	nameTwo := "ramesh"
	fmt.Println(nameTwo)

	// isme pehle declare kiya hai, uske baad asig kiya hai value
	var nameThree string

	nameThree = "mukesh"
	fmt.Println((nameThree))

}
