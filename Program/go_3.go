package main

import "fmt"

func main3() {
	// loop
	// ---------------------------------------------------------------------------------------------

	// while loop
	i := 1
	for i <= 3 {
		fmt.Println(i)
		i += 1
	}

	// infinite loop
	for {
		fmt.Println(1)
		break
	}

	// classic for loop, with continue
	for i := 0; i < 3; i++ {
		if i == 2 {
			continue
		}
		fmt.Println(i)
	}

	fmt.Println()
	// version 1.22 golang => range
	for i := range 3 {
		fmt.Println(i)
	}
}
