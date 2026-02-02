package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetLocation(locationName string) (ResponseLocationArea, error) {
	url := baseURL + "/location-area/" + locationName

	// check if the url is already on the cache:
	data, ok := c.cache.Get(url)
	if ok {
		locationResponse := ResponseLocationArea{}
		err := json.Unmarshal(data, &locationResponse)
		if err != nil {
			return ResponseLocationArea{}, err
		}
		return locationResponse, nil
	}

	// setup the http request:
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ResponseLocationArea{}, err
	}

	// make the http request:
	res, err := c.httpClient.Do(req)
	if err != nil {
		return ResponseLocationArea{}, err
	}
	defer res.Body.Close()

	data, err = io.ReadAll(res.Body)
	if err != nil {
		return ResponseLocationArea{}, err
	}

	c.cache.Add(url, data)

	locationResponse := ResponseLocationArea{}
	err = json.Unmarshal(data, &locationResponse)
	if err != nil {
		return ResponseLocationArea{}, err
	}

	return locationResponse, nil
}
