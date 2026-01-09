package main

import (
	"fmt"
	"os"
)

func main() {
	// memory := make([]int, 128)
	memory := []int{60, 33, 68, 79, 67, 84, 89, 80, 69, 32, 104, 116, 109, 108, 62, 13, 10, 60, 104, 116, 109, 108, 32, 108, 97, 110, 103, 61, 34, 101, 110, 34, 62, 13, 10, 60, 104, 101, 97, 100, 62, 13, 10, 32, 32, 32, 32, 60, 109, 101, 116, 97, 32, 99, 104, 97, 114, 115, 101, 116, 61, 34, 85, 84, 70, 45, 56, 34, 62, 13, 10, 32, 32, 32, 32, 60, 109, 101, 116, 97, 32, 110, 97, 109, 101, 61, 34, 118, 105, 101, 119, 112, 111, 114, 116, 34, 32, 99, 111, 110}
	argument := os.Args[1:]

	if len(argument) != 1 {
		return
	}

	commands := argument[0]
	pointer := 0

	for x := range commands {
		switch commands[x] {
		case '+':
			memory[pointer]++
		case '-':
			memory[pointer]--
		case '>':
			pointer++
		case '<':
			pointer--
		case '[':
			continue
		case ']':
			continue
		case '.':
			fmt.Printf("%c", rune(memory[pointer]))
			// fmt.Print(memory[pointer])
		}	
		
	}

	// fmt.Println(commands)
	// fmt.Println(memory)
}