// Author: Mr Coxall
// Version: 1.0.0
// Date: 2025-01-01
// Fileoverview: This program print out the letters of the alphabet from A to z.

package main

import "fmt"

func main() {
	// variable declaration
	var characterASCIINumber int
	var characterASCIIString string

	// start out printing the CAPITAL letters
	fmt.Println("The letters of the alphabet from A to Z are:")

	// loop to print CAPITAL letters from A to Z
	// ASCII values: A = 65, Z = 90
	for characterASCIINumber = 65; characterASCIINumber <= 90; characterASCIINumber++ {
		characterASCIIString = string(rune(characterASCIINumber))
		fmt.Printf("%s\n", characterASCIIString)
	}

	// now print the small letters
	fmt.Println("\nThe letters of the alphabet from a to z are:")

	// loop to print small letters from a to z
	// ASCII values: a = 97, z = 122
	for characterASCIINumber = 97; characterASCIINumber <= 122; characterASCIINumber++ {
		characterASCIIString = string(rune(characterASCIINumber))
		fmt.Printf("%s\n", characterASCIIString)
	}

	fmt.Println("\nDone.")
}
