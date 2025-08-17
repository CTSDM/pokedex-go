package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, options []string) error {
	pokemonName := options[0]
	// before calling the api we check if the pokemon has already been caught
	_, ok := cfg.pokemonCaught[pokemonName]
	if ok {
		fmt.Printf("Pokemon %s has already been caught!\n", pokemonName)
		return nil
	}

	pokemonResponse, err := cfg.pokeClient.ListPokemons(pokemonName)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	if isCaught := tryCatch(pokemonResponse.BaseExperience); isCaught {
		fmt.Printf("Pokemon %s has been caught!\n", pokemonName)
		cfg.pokemonCaught[pokemonName] = pokemonResponse
	} else {
		fmt.Printf("Pokemon %s has escaped...\n", pokemonName)
	}

	return nil
}

func tryCatch(pokemonBaseExperience int) bool {
	fmt.Println(pokemonBaseExperience)
	randomNumber := rand.Float64() * 310
	val := float64(pokemonBaseExperience)

	if randomNumber > val {
		return true
	}
	return false

}
