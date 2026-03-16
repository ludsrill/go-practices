package main

import (
	"fmt"
	"strings"
	"os"
)


func main() {
	type FullName struct {
		fname string
		lname string
	}
	var sliceData []FullName
	var fileName string

	fmt.Println("Please write the file name")
	fmt.Scan(&fileName)

	data, _ := os.ReadFile(fileName)

	splittingFile := strings.Split(string(data), "\n")

	for _, line := range splittingFile {
		
		
		splitLine:= strings.Split(line, " ")
		if len(splitLine) < 2 {
			continue
		}
		sliceData = append(sliceData, FullName{fname: splitLine[0], lname: splitLine[1]})
	}

	for _, fullName := range sliceData {
		fmt.Printf("%s %s\n", fullName.fname, fullName.lname)
	}

}