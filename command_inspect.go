package main

import (
	"fmt"

	"github.com/CTSDM/pokedex-golang/internal/pokeapi"
)

func commandInspect(cfg *config, options []string) error {
	pokemonName := options[0]
	// before calling the api we check if the pokemon has already been caught
	pokemon, ok := cfg.pokemonCaught[pokemonName]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	printStats(pokemon)
	return nil
}

func printStats(pokemon pokeapi.Pokemon) {
	fmt.Printf("Name: %v\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)

	statsSlice := pokemon.Stats
	fmt.Println("Stats:")
	for _, val := range statsSlice {
		toPrint := false
		switch val.Stat.Name {
		case "hp":
			toPrint = true
		case "attack":
			toPrint = true
		case "defense":
			toPrint = true
		case "special-attack":
			toPrint = true
		case "special-defense":
			toPrint = true
		case "speed":
			toPrint = true
		}
		if toPrint {
			fmt.Printf("  -%s: %v\n", val.Stat.Name, val.BaseStat)
		}
	}

	typesSlice := pokemon.Types
	fmt.Println("Types:")
	for _, val := range typesSlice {
		fmt.Printf("  - %s\n", val.Type.Name)
	}
}
