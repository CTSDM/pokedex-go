package main

import (
	"encoding/json"

	"github.com/CTSDM/pokedex-golang/internal/pokeapi"
)

type Responses interface {
	pokeapi.Location | pokeapi.Explore
}

func addToCache[T Responses](cfg *config, endpoint *string, data T) error {
	// we need to convert the struct into []bytes
	rawData, err := json.Marshal(data)
	if err != nil {
		return err
	}
	cfg.pokeCache.Add(*endpoint, rawData)
	return nil
}

func getFromCache[T Responses](cfg *config, key *string) (T, bool, error) {
	var structData T
	if key == nil {
		return structData, false, nil
	}
	rawData, ok := cfg.pokeCache.Get(*key)
	if !ok {
		return structData, false, nil
	}
	// we need to convert from raw bytes to a struct, that is, unmarshal!
	err := json.Unmarshal(rawData, &structData)
	if err != nil {
		return structData, false, err
	}

	return structData, true, nil
}
