package main

import (
	"errors"
	"fmt"

	"github.com/CTSDM/pokedex-golang/internal/pokeapi"
)

func commandExplore(cfg *config, options []string) error {
	if len(options) == 0 {
		return errors.New("Usage is 'explore <area_name'. Please provide an area name")
	}

	areaName := options[0]
	exploreResponse, found, err := getFromCache[pokeapi.Explore](cfg, &areaName)
	if err != nil {
		return err
	}
	if !found {
		exploreResponse, err = cfg.pokeClient.ListExplore(areaName)
		if err != nil {
			return err
		}
		err = addToCache(cfg, &areaName, exploreResponse)
		if err != nil {
			return err
		}
	}

	for _, pokemonEncounter := range exploreResponse.PokemonEncounters {
		fmt.Println(pokemonEncounter.Pokemon.Name)
	}

	return nil
}
