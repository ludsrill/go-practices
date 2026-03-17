package main

import (
	"fmt"
	"strconv"  
	"slices"
)

func main() {

	var input string
	slice := []int{}

	fmt.Printf("Please insert your input:\n")	
	fmt.Scan(&input)

	for input != "X" {
		
		toInt, _ := strconv.Atoi(input)
		slice = append(slice, toInt)
		slices.Sort(slice)
		fmt.Println(slice)
		
		fmt.Printf("Please insert your input:\n")
		fmt.Scan(&input)
	}

	fmt.Printf("Program finished by user")



}