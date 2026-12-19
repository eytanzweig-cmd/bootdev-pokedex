package main

import (
	"fmt"
	"github.com/eytanzweig-cmd/bootdev-pokedex/internal/pokeapi"

)

func commandExplore(cfg *config, param []string) error {
	if len(param) == 0 {
		return fmt.Errorf("No area name to explore provided")
	}
	fmt.Printf("Exploring %s...\n",param[0])
	fmt.Printf("Found Pokemon:\n")

	URL := "https://pokeapi.co/api/v2/location-area/" + param[0] + "/"
 	pokemonList, err := pokeapi.GetLocAreaDetail(cfg.client, cfg.cache, URL)

 	for i := range pokemonList {
		fmt.Println(pokemonList[i])
	}
	// return statement just to avoid error marking
	return err
}
