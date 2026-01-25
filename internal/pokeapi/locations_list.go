package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) ListLocations(pageURL *string) (ResponseShallowLocationAreas, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}
	// check if the url is already on the cache:
	data, ok := c.cache.Get(url)
	if ok {
		locationsResponse := ResponseShallowLocationAreas{}
		err := json.Unmarshal(data, &locationsResponse)
		if err != nil {
			return ResponseShallowLocationAreas{}, err
		}
		return locationsResponse, nil
	}

	// setup the http request:
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ResponseShallowLocationAreas{}, err
	}

	// make the http request:
	res, err := c.httpClient.Do(req)
	if err != nil {
		return ResponseShallowLocationAreas{}, err
	}
	defer res.Body.Close()

	data, err = io.ReadAll(res.Body)
	if err != nil {
		return ResponseShallowLocationAreas{}, err
	}

	c.cache.Add(url, data)

	locationsResponse := ResponseShallowLocationAreas{}
	err = json.Unmarshal(data, &locationsResponse)
	if err != nil {
		return ResponseShallowLocationAreas{}, err
	}

	return locationsResponse, nil
}
