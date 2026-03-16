package main

import (
	"fmt"
	"bufio"
	"os"
	"encoding/json"
	"strings"
)

func main() {
	var username string
	var address string

	reader := bufio.NewReader(os.Stdin)
	
	data := make(map[string]string)

	fmt.Println("Please insert your name")
	username, _ = reader.ReadString('\n')
	username = strings.TrimSpace(username)

	data["name"] = username

	fmt.Println("Please insert your address")
	address, _ = reader.ReadString('\n')
	address = strings.TrimSpace(address)


	data["address"] = address

	jsonData, _ := json.Marshal(data)

	fmt.Println(string(jsonData))
}