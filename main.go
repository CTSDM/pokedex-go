package main

import (
	"time"

	"github.com/CTSDM/pokedex-golang/internal/pokeapi"
	"github.com/CTSDM/pokedex-golang/internal/pokecache"
)

func main() {
	cfg := loadData()
	repl(cfg)
}

func loadData() *config {
	pokeClient := pokeapi.NewClient(10 * time.Second)
	pokeCache := pokecache.NewCache(10 * time.Second)
	baseURL := "https://pokeapi.co/api/v2/location-area?offset=0&limit=20"
	cfg := &config{
		pokeClient:    pokeClient,
		pokeCache:     pokeCache,
		next:          &baseURL,
		pokemonCaught: map[string]pokeapi.Pokemon{},
	}

	return cfg
}
