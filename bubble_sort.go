package main

import (
	"fmt"
	"bufio"
	"os"
	"strings"
	"strconv"
)

func Swap(integers []int, position int) {
	bubble := integers[position]
	integers[position] = integers[position + 1]
	integers[position + 1] = bubble
}

func BubbleSort(integers []int) {
    for i := 0; i < len(integers)-1; i++ {
        for j := 0; j < len(integers)-1-i; j++ {
            if integers[j] > integers[j+1] {
                Swap(&integers, j)
            }
        }
    }
    fmt.Println(integers)
}

func main() {
	var data string
	var numbers []int
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Write a sequence of ten integers to sort")
	data, _ = reader.ReadString('\n')
	data = strings.TrimSpace(data)
	getNumbers := strings.Split(data, " ") 

	for _, value := range getNumbers {
		conversion, _ := strconv.Atoi(value)
		numbers = append(numbers, conversion)
	}

	BubbleSort(numbers)	

}