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
	pokeDex      *map[string]pokeapi.Pokemon
}

func main() {
	newClient := pokeapi.NewClient()
	newCache := pokecache.NewCache(time.Minute * 5)
	newPokeDex := make(map[string]pokeapi.Pokemon, 0)
	cfg := config{
		landAreaNext: "https://pokeapi.co/api/v2/location-area",
		landAreaPrev: "",
		cmdRegistry:  getCommands(),
		client:       &newClient,
		cache:        &newCache,
		pokeDex:      &newPokeDex,
	}
	startRepl(&cfg)

}
