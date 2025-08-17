package pokeapi

import (
	"encoding/json"
	"errors"
	"net/http"
)

func (c *Client) ListPokemon(area string) (Explore, error) {
	url := BASE_URL + "/location-area/" + area

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Explore{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Explore{}, err
	}
	if res.StatusCode == 404 {
		return Explore{}, errors.New("area name not valid")
	}
	if res.StatusCode >= 500 {
		return Explore{}, errors.New("something went wrong with the pokeapi server")
	}
	if res.StatusCode == 400 {
		return Explore{}, errors.New("malformed request")
	}

	defer res.Body.Close()

	var exploreResponse Explore
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&exploreResponse)
	if err != nil {
		return Explore{}, err
	}

	return exploreResponse, nil
}
