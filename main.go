package main

import (
	"net/http"
	"time"

	"github.com/eytanzweig-cmd/bootdev-pokedex/internal/pokeapi"
	"github.com/eytanzweig-cmd/bootdev-pokedex/internal/pokecache"
)

type config struct {
	landAreaNext string
	landAreaPrev string
	cmdRegistry  map[string]cliCommand
	client       *http.Client
	cache        *pokecache.Cache
}

func main() {
	newclient := pokeapi.NewClient()
	newcache := pokecache.NewCache(time.Minute * 5)
	cfg := config{
		landAreaNext: "https://pokeapi.co/api/v2/location-area",
		landAreaPrev: "",
		cmdRegistry:  getCommands(),
		client:       &newclient,
		cache:        &newcache,
	}
	startRepl(&cfg)

}
