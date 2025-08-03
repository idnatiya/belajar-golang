package main

import "fmt"

func main() {
	var numbers = []string{"one", "two", "three", "four", "five"}

	for i := 0; i < len(numbers); i++ {
		fmt.Println(numbers[i])
	}
}
