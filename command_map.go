package main

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/CTSDM/pokedex-golang/internal/pokeapi"
)

func mapCommand(endpoint *string, cfg *config) error {
	// before calling the API endpoint, let's check the cache!
	locationList, found, err := getFromCache(cfg, endpoint)
	if err != nil {
		return err
	}
	if !found {
		// if there is no cache we call the api and add the entry to the cache
		locationList, err = cfg.pokeClient.ListLocations(endpoint)
		if err != nil {
			return err
		}
		err = addToCache(cfg, endpoint, locationList)
		if err != nil {
			return err
		}
	}
	cfg.SetNext(&locationList.Next)
	cfg.SetPrevious(&locationList.Previous)

	for _, item := range locationList.Results {
		fmt.Println(item.Name)
	}

	return nil
}

func mapForward(cfg *config) error {
	endpoint := cfg.GetNext()
	err := mapCommand(endpoint, cfg)
	if err != nil {
		return err
	}
	return nil
}

func mapBackward(cfg *config) error {
	endpoint := cfg.GetPrevious()
	if endpoint == nil || *endpoint == "" {
		return errors.New("you're on the first page.")
	}
	err := mapCommand(endpoint, cfg)
	if err != nil {
		return err
	}
	return nil
}

func addToCache(cfg *config, endpoint *string, data pokeapi.Location) error {
	// we need to convert the struct into []bytes
	rawData, err := json.Marshal(data)
	if err != nil {
		return err
	}
	cfg.pokeCache.Add(*endpoint, rawData)
	return nil
}

func getFromCache(cfg *config, endpoint *string) (pokeapi.Location, bool, error) {
	if endpoint == nil {
		return pokeapi.Location{}, false, nil
	}
	rawData, ok := cfg.pokeCache.Get(*endpoint)
	if !ok {
		return pokeapi.Location{}, false, nil
	}
	// we need to convert from raw bytes to a struct, that is, unmarshal!
	var structData pokeapi.Location
	err := json.Unmarshal(rawData, &structData)
	if err != nil {
		return pokeapi.Location{}, false, err
	}

	return structData, true, nil
}
