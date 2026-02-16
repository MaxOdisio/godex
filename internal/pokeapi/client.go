package pokeapi

import (
	"net/http"
	"time"

	"github.com/maxodisio/godex/internal/pokecache"
)

// Client -
type Client struct {
	httpClient http.Client
	cache      pokecache.Cache
	pokedex    map[string]Pokemon
}

// NewClient -
func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache:   *pokecache.NewCache(cacheInterval),
		pokedex: map[string]Pokemon{},
	}
}
