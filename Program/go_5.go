package main

import "fmt"

// numbered sequence of specific length
func main() {

	// zeroed value mean accoring to array type it insert data into it, with default data as
	// int => 0, bool => false, string => ""
	var nums [4]int
	fmt.Println(len(nums))      // array length
	fmt.Println("Array:", nums) // [0 0 0 0]
	nums[0] = 20                // adding data in index 0 as 20
	fmt.Println(nums[0])
	fmt.Println("New Array:", nums)

	//
	var vals [4]bool
	fmt.Println(vals) // [false false false false]

	vals[2] = true
	fmt.Println(vals)

	// to declare in single line
	numsOne := [3]int{1, 2, 3}
	fmt.Println(numsOne)

	// 2d array in golang
	numsTwo := [2][2]int{{2, 3}, {5, 6}}
	fmt.Println(numsTwo)

	fmt.Println()
	// array mostily use in golang, when you know about the length of the array other wise we use slice in golang
	// for memory optimize we use array

	// -----------------------------------------------------------------------------------------------------------------

	// slice -> dynamic array
	// most used construct in go
	// useful method

	// uninitialized slice is nil => nil (null) in go
	var slOne []int
	fmt.Println(slOne == nil)
	fmt.Println(len(slOne))
	fmt.Println(slOne)

	// slice mai hi agar jab declare hota hai sab nil nhi dena chate hai toh aise karna padega
	// first parameter in make => array declare
	// second => length in starting
	// third => capacity => matlab array mai last kitne ja sakte hai, make([]int, 2, 5)
	var slTwo = make([]int, 2, 5)
	fmt.Println(slTwo)
	fmt.Println(slTwo == nil)
	fmt.Println(cap(slTwo)) // output = 2, capacity = maximum number of elements can fit

	// adding data into array
	slTwo = append(slTwo, 1)
	fmt.Println(slTwo)

	// already it have 3 data in array, now we will add more 4 and the capacity of array it chnage to 5 * 2 = 10
	// current capcity * 2 => 5 * 2 = 10 => 10 * 2 = 20
	slTwo = append(slTwo, 1)
	slTwo = append(slTwo, 1)
	slTwo = append(slTwo, 1)
	slTwo = append(slTwo, 1)
	fmt.Println(cap(slTwo))

	// acutlay we need to do like this
	var slThree = make([]int, 0, 5)

	slThree = append(slThree, 2)
	slThree = append(slThree, 3)
	fmt.Println(slThree) // output: [2 3] => it doesnt add by default 0 in array => like this : [0 0 2 3]

	// direct creating a array
	slFour := []int{}
	slFour = append(slFour, 10)
	slFour = append(slFour, 5)
	fmt.Println(slFour)
	fmt.Println(cap(slFour))
	fmt.Println(len(slFour))

	// slFour[3] = 1
	// fmt.Println(slFour) cant add in this beacuse we can assing the length

	// slThree[10] = 1
	// fmt.Println(slThree) fix the error using chatgpt

	// copy function
	var slCopyThree = make([]int, len(slThree))

	slCopyThree = append(slCopyThree, 2) // adding data into slcopy array
	fmt.Println(slCopyThree, slThree)

	copy(slCopyThree, slThree)
	fmt.Println(slCopyThree)

	// slice operator
	var slOnee = []int{1, 2, 3, 4, 5}
	fmt.Println(slOnee[0:2])
	fmt.Println(slOnee[0:])
	fmt.Println(slOnee[:2])
	// s[a:b:c] // low = a, high = b, max = c
	fmt.Println("=>", slOnee[0:2:2]) // length=2, capacity=2
	fmt.Println("=>", slOnee[0:2:5]) // length=2, capacity=5

}
