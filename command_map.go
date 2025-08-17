package main

import (
	"errors"
	"fmt"

	"github.com/CTSDM/pokedex-golang/internal/pokeapi"
)

func mapCommand(cfg *config, endpoint *string) error {
	// before calling the API endpoint, let's check the cache!
	locationList, found, err := getFromCache[pokeapi.Location](cfg, endpoint)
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

func commandMapForward(cfg *config, options []string) error {
	endpoint := cfg.GetNext()
	err := mapCommand(cfg, endpoint)
	if err != nil {
		return err
	}
	return nil
}

func commandMapBackward(cfg *config, options []string) error {
	endpoint := cfg.GetPrevious()
	if endpoint == nil || *endpoint == "" {
		return errors.New("you're on the first page.")
	}
	err := mapCommand(cfg, endpoint)
	if err != nil {
		return err
	}
	return nil
}
