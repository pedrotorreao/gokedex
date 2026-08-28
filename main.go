package main

import (
	"time"

	"github.com/pedrotorreao/gokedex/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	cfg := &config{
		pokeApiClient: pokeClient,
	}
	cfg.commands = getCommandRegistry()
	replInit(cfg)
}
