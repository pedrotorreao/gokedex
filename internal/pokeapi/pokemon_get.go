package pokeapi

import (
	"encoding/json"
	"fmt"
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
		Height:         pokemonResponse.Height,
		Weight:         pokemonResponse.Weight,
		Stats:          pokemonResponse.Stats,
		Types:          pokemonResponse.Types,
	}
}

func (c *Client) GetFromPokedex(pokemonName string) (Pokemon, bool) {
	pokemon, ok := c.pokedex.caught[pokemonName]
	if !ok {
		fmt.Printf("you haven't caught %s yet\n", pokemonName)

		return Pokemon{}, false
	}
	return pokemon, true
}

func (c *Client) GetPokedex() []string {
	var allPokemonsCaught []string
	for pokemon := range c.pokedex.caught {
		allPokemonsCaught = append(allPokemonsCaught, pokemon)
	}
	return allPokemonsCaught
}
