package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetPokemon(pokemonName string) (ResponsePokemon, error) {
	url := baseURL + "/pokemon/" + pokemonName

	// check if the url is already on the cache:
	data, ok := c.cache.Get(url)
	if ok {
		pokemonResponse := ResponsePokemon{}
		err := json.Unmarshal(data, &pokemonResponse)
		if err != nil {
			return ResponsePokemon{}, err
		}
		return pokemonResponse, nil
	}

	// setup the http request:
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ResponsePokemon{}, err
	}

	// make the http request:
	res, err := c.httpClient.Do(req)
	if err != nil {
		return ResponsePokemon{}, err
	}
	defer res.Body.Close()

	data, err = io.ReadAll(res.Body)
	if err != nil {
		return ResponsePokemon{}, err
	}

	c.cache.Add(url, data)

	pokemonResponse := ResponsePokemon{}
	err = json.Unmarshal(data, &pokemonResponse)
	if err != nil {
		return ResponsePokemon{}, err
	}

	return pokemonResponse, nil
}

func (c *Client) AddToPokedex(pokemonName string, pokemonResponse ResponsePokemon) {
	c.pokedex.caught[pokemonName] = Pokemon{
		Name:           pokemonResponse.Name,
		BaseExperience: pokemonResponse.BaseExperience,
	}
}
