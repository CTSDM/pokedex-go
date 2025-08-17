package main

import (
	"fmt"

	"github.com/CTSDM/pokedex-golang/internal/pokeapi"
)

func commandPokedex(c *config, options []string) error {
	printPokedex(c.pokemonCaught)
	return nil
}

func printPokedex(pokemons map[string]pokeapi.Pokemon) {
	if len(pokemons) == 0 {
		fmt.Println("you have not caught any pokemon yet...")
		return
	}

	fmt.Println("Your Pokedex:")
	for _, val := range pokemons {
		fmt.Printf("  - %s\n", val.Name)
	}
}
