package main

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
)

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config, args string) error
}

func getCommandRegistry() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex.",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message.",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Get the next page of locations.",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Get the list of all the pokemons located in the given area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all the pokemons you've caught",
			callback:    commandPokedex,
		},
	}
}

func commandExit(cfg *config, args string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args string) error {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")

	for _, cmd := range getCommandRegistry() {
		fmt.Printf("- %s: %s\n", cmd.name, cmd.description)
	}

	return nil
}

func commandMapf(cfg *config, args string) error {
	locationsResponse, err := cfg.pokeApiClient.ListLocations(cfg.nextLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationsResponse.Next
	cfg.prevLocationsURL = locationsResponse.Previous

	for _, location := range locationsResponse.Results {
		fmt.Println(location.Name)
	}

	return nil
}

func commandMapb(cfg *config, args string) error {
	if cfg.prevLocationsURL == nil {
		return errors.New("you're on the first page")
	}

	locationsResponse, err := cfg.pokeApiClient.ListLocations(cfg.prevLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationsResponse.Next
	cfg.prevLocationsURL = locationsResponse.Previous

	for _, location := range locationsResponse.Results {
		fmt.Println(location.Name)
	}

	return nil
}

func commandExplore(cfg *config, args string) error {
	if args == "" {
		return errors.New("you must provide a location area name")
	}

	fmt.Printf("Exploring %s...\n", args)

	locationResponse, err := cfg.pokeApiClient.GetLocation(args)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, encounter := range locationResponse.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *config, args string) error {
	if args == "" {
		return errors.New("you must provide a pokemon name")
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", args)

	pokemonResponse, err := cfg.pokeApiClient.GetPokemon(args)
	if err != nil {
		return err
	}

	// Catch probability logic: harder for higher base experience
	// Most Pokemon have base experience between 30 and 300, max is 608.
	// Using 700 as the upper limit for the random throw.
	const catchDifficulty = 700
	if rand.Intn(catchDifficulty) > pokemonResponse.BaseExperience {
		cfg.pokeApiClient.AddToPokedex(pokemonResponse.Name, pokemonResponse)
		fmt.Printf("%s was caught!\n", pokemonResponse.Name)
	} else {
		fmt.Printf("%s escaped!\n", pokemonResponse.Name)
	}

	return nil
}

func commandInspect(cfg *config, args string) error {
	if args == "" {
		return errors.New("you must provide a pokemon name")
	}

	pokemon, ok := cfg.pokeApiClient.GetFromPokedex(args)
	if !ok {
		return nil
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Base Experience: %d\n", pokemon.BaseExperience)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)

	fmt.Printf("Stats:\n")
	for _, stat := range pokemon.Stats {
		fmt.Printf(" - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Printf("Types:\n")
	for _, t := range pokemon.Types {
		fmt.Printf(" - %s\n", t.Type.Name)
	}

	return nil
}

func commandPokedex(cfg *config, args string) error {
	fmt.Printf("Your Pokedex:\n")
	for _, pokemon := range cfg.pokeApiClient.GetPokedex() {
		fmt.Printf(" - %s\n", pokemon)
	}
	return nil
}
