package main

import "fmt"

// first => "main" likho agar file ko run karna hai toha
func first() {
	// start from here, main function
	fmt.Println("Hello World")
}

// to run program manuliy: go build filepath, ./filename which is create on build
// PS C:\Users\user\Desktop\GO> go build program/main.go
// PS C:\Users\user\Desktop\GO> ./main
// Hello World

// for automatic : cmd => go run filepath
// PS C:\Users\user\Desktop\GO> go run program/main.go
// Hello World
