package main

import (
	"time"

	"github.com/CTSDM/pokedex-golang/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(10 * time.Second)
	cfg := &config{
		pokeClient: pokeClient,
	}

	repl(cfg)
}
