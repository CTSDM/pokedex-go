package main

import (
	"fmt"
)

func commandHelp(cfg *config, options []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for key, value := range getCommands() {
		fmt.Printf("%s: %v\n", key, value.description)
	}
	return nil
}
