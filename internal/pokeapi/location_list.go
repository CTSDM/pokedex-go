package pokeapi

import (
	"encoding/json"
	"errors"
	"net/http"
)

func (c *Client) ListLocations(pageURL *string) (Location, error) {
	url := BASE_URL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Location{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Location{}, err
	}
	if res.StatusCode >= 500 {
		return Location{}, errors.New("something went wrong with the pokeapi server")
	}
	defer res.Body.Close()

	var locationResponse Location
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&locationResponse)
	if err != nil {
		return Location{}, err
	}

	return locationResponse, nil
}
