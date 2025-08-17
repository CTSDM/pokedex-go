package main

import (
	"errors"
	"fmt"
)

func mapCommand(endpoint *string, cfg *config) error {
	locationList, err := cfg.pokeClient.ListLocations(endpoint)
	if err != nil {
		return err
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
