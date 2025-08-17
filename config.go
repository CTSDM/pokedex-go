package main

import "github.com/CTSDM/pokedex-golang/internal/pokeapi"

type config struct {
	next       *string
	previous   *string
	pokeClient pokeapi.Client
}

func (c *config) SetNext(val *string) {
	c.next = val
}

func (c *config) SetPrevious(val *string) {
	c.previous = val
}

func (c *config) GetNext() *string {
	return c.next
}

func (c *config) GetPrevious() *string {
	return c.previous
}
