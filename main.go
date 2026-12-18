package main

import (
	"net/http"

	"github.com/eytanzweig-cmd/bootdev-pokedex/internal/pokeapi"
)

type config struct {
	landAreaNext string
	landAreaPrev string
	cmdRegistry  map[string]cliCommand
	client       http.Client
}

func main() {
	newclient := pokeapi.NewClient()
	cfg := config{
		landAreaNext: "https://pokeapi.co/api/v2/location-area",
		landAreaPrev: "",
		cmdRegistry:  getCommands(),
		client:       newclient,
	}
	startRepl(&cfg)

}
