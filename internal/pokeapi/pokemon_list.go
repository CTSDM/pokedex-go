package pokeapi

import (
	"encoding/json"
	"errors"
	"net/http"
)

func (c *Client) ListPokemons(pokemon string) (Pokemon, error) {
	url := BASE_URL + "/pokemon/" + pokemon

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, err
	}
	if res.StatusCode == 404 {
		return Pokemon{}, errors.New("pokemon not found")
	}
	if res.StatusCode == 400 {
		return Pokemon{}, errors.New("malformed request")
	}
	if res.StatusCode >= 500 {
		return Pokemon{}, errors.New("something went wrong with the pokeapi server")
	}

	defer res.Body.Close()
	var pokemonResponse Pokemon
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&pokemonResponse)
	if err != nil {
		return Pokemon{}, err
	}

	return pokemonResponse, nil
}
