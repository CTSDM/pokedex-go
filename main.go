package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		wordsInput := scanner.Text()
		words := cleanInput(wordsInput)
		if len(words) == 0 {
			continue
		}

		fmt.Printf("Your command was: %v\n", words[0])
	}
}

func cleanInput(text string) []string {
	result := strings.Fields(strings.ToLower(text))
	return result
}
