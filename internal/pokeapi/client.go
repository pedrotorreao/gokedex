package pokeapi

import (
	"net/http"
	"time"

	"github.com/pedrotorreao/gokedex/internal/pokecache"
)

type Client struct {
	cache      pokecache.Cache
	pokedex    Pokedex
	httpClient http.Client
}

func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		cache:   *pokecache.NewCache(cacheInterval),
		pokedex: *NewPokedex(),
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}
