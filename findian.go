package main

import (
	"fmt"
	"strings"
)

func main() {
	var getWord string

	fmt.Println("Now write down your word")
	fmt.Scan(&getWord)

	getWord = string.ToLower(getWord)

	if strings.HasPrefix(getWord, "i") && strings.HasSuffix(getWord, "n") && strings.Contains(getWord, "a") {
		fmt.Printf("Found!\n")
	} else {
		fmt.Printf("Not Found!\n")
	}

}
