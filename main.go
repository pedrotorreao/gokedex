package main

import (
	"time"

	"github.com/pedrotorreao/gokedex/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		pokeApiClient: pokeClient,
	}
	replInit(cfg)
}
